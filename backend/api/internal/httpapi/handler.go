package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/digimo82/clonet/backend/api/internal/identity"
)

type Handler struct {
	logger *slog.Logger
	mux    *http.ServeMux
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

func NewHandler(logger *slog.Logger) http.Handler {
	return newHandler(logger, nil, nil)
}

func NewHandlerWithIdentity(logger *slog.Logger, verifier identity.TokenVerifier, accounts identity.AccountResolver) http.Handler {
	return newHandler(logger, verifier, accounts)
}

func newHandler(logger *slog.Logger, verifier identity.TokenVerifier, accounts identity.AccountResolver) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	h := &Handler{logger: logger, mux: http.NewServeMux()}
	h.mux.HandleFunc("GET /healthz", h.health)
	h.mux.HandleFunc("GET /v1/meta", h.meta)
	me := http.Handler(http.HandlerFunc(h.me))
	if verifier != nil && accounts != nil {
		me = identity.Middleware(verifier, accounts, me)
	}
	h.mux.Handle("GET /v1/me", me)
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

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
