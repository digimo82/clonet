package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/digimo82/clonet/backend/api/internal/identity"
)

type deviceRepository interface {
	IssueEnrollment(context.Context, string, time.Duration) (string, time.Time, error)
	Enroll(context.Context, string, string) (device.Device, string, error)
	Authenticate(context.Context, string) (device.Device, error)
	Get(context.Context, string, string) (device.Device, error)
	List(context.Context, string) ([]device.Device, error)
	Revoke(context.Context, string, string) error
	CreateGrant(context.Context, string, string, string, device.Capability) (device.SharingGrant, error)
	ListGrants(context.Context, string, string) ([]device.SharingGrant, error)
	RevokeGrant(context.Context, string, string) error
}

type Handler struct {
	logger     *slog.Logger
	mux        *http.ServeMux
	devices    deviceRepository
	lines      lineRepository
	lineGrants lineGrantRepository
	presence   presenceRepository
}

type response struct {
	Status string `json:"status"`
}

type metadata struct {
	Name       string `json:"name"`
	APIVersion string `json:"api_version"`
}

type currentUser struct {
	AccountID string `json:"account_id"`
}

type enrollmentRequest struct {
	TTLSeconds int `json:"ttl_seconds,omitempty"`
}

type enrollmentResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type consumeEnrollmentRequest struct {
	Token string `json:"token"`
	Name  string `json:"name"`
}

type enrolledDeviceResponse struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	Credential string    `json:"credential"`
}

type deviceHeartbeatResponse struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type createGrantRequest struct {
	GranteeAccountID string `json:"grantee_account_id"`
	Capability       string `json:"capability"`
}

type deviceContextKey struct{}

func NewHandler(logger *slog.Logger) http.Handler {
	return newHandler(logger, nil, nil, nil)
}

func NewHandlerWithIdentity(logger *slog.Logger, verifier identity.TokenVerifier, accounts identity.AccountResolver) http.Handler {
	return newHandler(logger, verifier, accounts, nil)
}

func NewHandlerWithServices(logger *slog.Logger, verifier identity.TokenVerifier, accounts identity.AccountResolver, devices deviceRepository) http.Handler {
	return newHandler(logger, verifier, accounts, devices)
}

func newHandler(logger *slog.Logger, verifier identity.TokenVerifier, accounts identity.AccountResolver, devices deviceRepository) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	h := &Handler{logger: logger, mux: http.NewServeMux(), devices: devices}
	if lines, ok := devices.(lineRepository); ok {
		h.lines = lines
	}
	if grants, ok := devices.(lineGrantRepository); ok {
		h.lineGrants = grants
	}
	if presence, ok := devices.(presenceRepository); ok {
		h.presence = presence
	}
	h.mux.HandleFunc("GET /healthz", h.health)
	h.mux.HandleFunc("GET /v1/meta", h.meta)

	me := http.Handler(http.HandlerFunc(h.me))
	if verifier != nil && accounts != nil {
		me = identity.Middleware(verifier, accounts, me)
	}
	h.mux.Handle("GET /v1/me", me)

	if devices != nil && verifier != nil && accounts != nil {
		owner := func(pattern string, handler http.HandlerFunc) {
			h.mux.Handle(pattern, identity.Middleware(verifier, accounts, handler))
		}
		h.mux.Handle("GET /v1/access/devices", identity.Middleware(verifier, accounts, http.HandlerFunc(h.listAccessible)))
		owner("POST /v1/devices/enrollments", h.issueEnrollment)
		owner("GET /v1/devices", h.listDevices)
		owner("GET /v1/devices/{deviceID}", h.getDevice)
		owner("DELETE /v1/devices/{deviceID}", h.revokeDevice)
		owner("POST /v1/devices/{deviceID}/grants", h.createGrant)
		owner("GET /v1/devices/{deviceID}/grants", h.listGrants)
		owner("DELETE /v1/device-grants/{grantID}", h.revokeGrant)
		if h.lines != nil {
			owner("POST /v1/devices/{deviceID}/lines", h.createLine)
			owner("GET /v1/devices/{deviceID}/lines", h.listLines)
			owner("PATCH /v1/devices/{deviceID}/lines/{lineID}", h.updateLine)
			if h.lineGrants != nil {
				owner("POST /v1/devices/{deviceID}/lines/{lineID}/grants", h.createLineGrant)
				owner("GET /v1/devices/{deviceID}/lines/{lineID}/grants", h.listLineGrants)
			}
		}
		h.mux.HandleFunc("POST /v1/device-enrollments/consume", h.consumeEnrollment)
		h.mux.Handle("POST /v1/device/heartbeat", deviceMiddleware(devices, http.HandlerFunc(h.deviceHeartbeat)))
		if h.presence != nil {
			h.mux.Handle("GET /v1/device/ws", deviceMiddleware(devices, http.HandlerFunc(h.deviceWebSocket)))
		}
	}
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	h.mux.ServeHTTP(w, r)
	h.logger.Info("http request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, response{Status: "ok"})
}

func (h *Handler) meta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, metadata{Name: "CLONET API", APIVersion: "v1"})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		http.Error(w, "authentication is not configured", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, currentUser{AccountID: principal.AccountID})
}

func (h *Handler) issueEnrollment(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req enrollmentRequest
	if r.ContentLength != 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
	}
	ttl := device.DefaultEnrollmentTTL
	if req.TTLSeconds != 0 {
		ttl = time.Duration(req.TTLSeconds) * time.Second
	}
	token, expiresAt, err := h.devices.IssueEnrollment(r.Context(), principal.AccountID, ttl)
	if err != nil {
		if errors.Is(err, device.ErrInvalidInput) {
			http.Error(w, "invalid enrollment lifetime", http.StatusBadRequest)
			return
		}
		h.logger.Error("issue device enrollment", "error", err)
		http.Error(w, "could not create enrollment", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, enrollmentResponse{Token: token, ExpiresAt: expiresAt})
}

func (h *Handler) consumeEnrollment(w http.ResponseWriter, r *http.Request) {
	var req consumeEnrollmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	registered, credential, err := h.devices.Enroll(r.Context(), req.Token, req.Name)
	if err != nil {
		if errors.Is(err, device.ErrInvalidInput) {
			http.Error(w, "invalid enrollment request", http.StatusBadRequest)
			return
		}
		if errors.Is(err, device.ErrInvalidEnrollment) {
			http.Error(w, "invalid or expired enrollment", http.StatusUnauthorized)
			return
		}
		h.logger.Error("consume device enrollment", "error", err)
		http.Error(w, "could not enroll device", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, enrolledDeviceResponse{
		ID: registered.ID, Name: registered.Name, CreatedAt: registered.CreatedAt, Credential: credential,
	})
}

func (h *Handler) listDevices(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	items, err := h.devices.List(r.Context(), principal.AccountID)
	if err != nil {
		h.logger.Error("list devices", "error", err)
		http.Error(w, "could not list devices", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": items})
}

func (h *Handler) getDevice(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	item, err := h.devices.Get(r.Context(), principal.AccountID, r.PathValue("deviceID"))
	if errors.Is(err, device.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.logger.Error("get device", "error", err)
		http.Error(w, "could not get device", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) revokeDevice(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	err := h.devices.Revoke(r.Context(), principal.AccountID, r.PathValue("deviceID"))
	if errors.Is(err, device.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.logger.Error("revoke device", "error", err)
		http.Error(w, "could not revoke device", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createGrant(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	var req createGrantRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	grant, err := h.devices.CreateGrant(r.Context(), principal.AccountID, r.PathValue("deviceID"), req.GranteeAccountID, device.Capability(req.Capability))
	if err != nil {
		switch {
		case errors.Is(err, device.ErrInvalidInput), errors.Is(err, device.ErrInvalidCapability):
			http.Error(w, "invalid sharing grant", http.StatusBadRequest)
		case errors.Is(err, device.ErrNotFound):
			http.NotFound(w, r)
		case errors.Is(err, device.ErrGrantExists):
			http.Error(w, "an active grant already exists for this capability", http.StatusConflict)
		default:
			h.logger.Error("create sharing grant", "error", err)
			http.Error(w, "could not create sharing grant", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusCreated, grant)
}

func (h *Handler) listGrants(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	deviceID := r.PathValue("deviceID")
	if _, err := h.devices.Get(r.Context(), principal.AccountID, deviceID); errors.Is(err, device.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		h.logger.Error("verify sharing grant owner", "error", err)
		http.Error(w, "could not list sharing grants", http.StatusInternalServerError)
		return
	}
	grants, err := h.devices.ListGrants(r.Context(), principal.AccountID, deviceID)
	if err != nil {
		h.logger.Error("list sharing grants", "error", err)
		http.Error(w, "could not list sharing grants", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"grants": grants})
}

func (h *Handler) revokeGrant(w http.ResponseWriter, r *http.Request) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	err := h.devices.RevokeGrant(r.Context(), principal.AccountID, r.PathValue("grantID"))
	if errors.Is(err, device.ErrGrantNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.logger.Error("revoke sharing grant", "error", err)
		http.Error(w, "could not revoke sharing grant", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deviceHeartbeat(w http.ResponseWriter, r *http.Request) {
	item, ok := r.Context().Value(deviceContextKey{}).(device.Device)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, deviceHeartbeatResponse{ID: item.ID, Name: item.Name, LastSeenAt: item.LastSeenAt})
}

func deviceMiddleware(repo deviceRepository, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		scheme, credential, found := strings.Cut(header, " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || credential == "" || strings.ContainsAny(credential, " \t\r\n") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		item, err := repo.Authenticate(r.Context(), credential)
		if err != nil {
			if errors.Is(err, device.ErrInvalidCredential) || errors.Is(err, device.ErrDeviceRevoked) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "device authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), deviceContextKey{}, item)))
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request must contain exactly one JSON value")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
