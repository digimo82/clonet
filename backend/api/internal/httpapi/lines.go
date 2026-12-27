package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/digimo82/clonet/backend/api/internal/identity"
)

type lineRepository interface {
	CreateLine(context.Context, string, string, string, device.LineKind) (device.Line, error)
	ListLines(context.Context, string, string) ([]device.Line, error)
	SetLineStatus(context.Context, string, string, string, device.LineStatus) (device.Line, error)
}


type lineGrantRepository interface {
	CreateLineGrant(context.Context, string, string, string, string, device.Capability) (device.SharingGrant, error)
	ListLineGrants(context.Context, string, string, string) ([]device.SharingGrant, error)
}

func (h *Handler) createLineGrant(w http.ResponseWriter, r *http.Request) {
	principal, ok := identityPrincipal(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req createGrantRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	grant, err := h.lineGrants.CreateLineGrant(r.Context(), principal, r.PathValue("deviceID"), r.PathValue("lineID"), req.GranteeAccountID, device.Capability(strings.TrimSpace(req.Capability)))
	if err != nil {
		switch {
		case errors.Is(err, device.ErrInvalidInput), errors.Is(err, device.ErrInvalidCapability):
			http.Error(w, "invalid line sharing grant", http.StatusBadRequest)
		case errors.Is(err, device.ErrNotFound), errors.Is(err, device.ErrLineNotFound):
			http.NotFound(w, r)
		case errors.Is(err, device.ErrGrantExists):
			http.Error(w, "an active grant already exists for this line and capability", http.StatusConflict)
		default:
			h.logger.Error("create line sharing grant", slog.String("error", err.Error()))
			http.Error(w, "could not create line sharing grant", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusCreated, grant)
}

func (h *Handler) listLineGrants(w http.ResponseWriter, r *http.Request) {
	principal, ok := identityPrincipal(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	deviceID, lineID := r.PathValue("deviceID"), r.PathValue("lineID")
	lines, err := h.lines.ListLines(r.Context(), principal, deviceID)
	if err != nil {
		if errors.Is(err, device.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.Error("verify line sharing grant owner", slog.String("error", err.Error()))
		http.Error(w, "could not list line sharing grants", http.StatusInternalServerError)
		return
	}
	found := false
	for _, line := range lines {
		if line.ID == lineID {
			found = true
			break
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	grants, err := h.lineGrants.ListLineGrants(r.Context(), principal, deviceID, lineID)
	if err != nil {
		h.logger.Error("list line sharing grants", slog.String("error", err.Error()))
		http.Error(w, "could not list line sharing grants", http.StatusInternalServerError)
		return
	}
	if grants == nil {
		grants = []device.SharingGrant{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"grants": grants})
}

type createLineRequest struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
}

type updateLineRequest struct {
	Status string `json:"status"`
}

type lineListResponse struct {
	Lines []device.Line `json:"lines"`
}

func (h *Handler) createLine(w http.ResponseWriter, r *http.Request) {
	principal, ok := identityPrincipal(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req createLineRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	line, err := h.lines.CreateLine(r.Context(), principal, r.PathValue("deviceID"), req.Label, device.LineKind(strings.TrimSpace(req.Kind)))
	if err != nil {
		switch {
		case errors.Is(err, device.ErrInvalidInput):
			http.Error(w, "invalid line", http.StatusBadRequest)
		case errors.Is(err, device.ErrNotFound):
			http.NotFound(w, r)
		default:
			h.logger.Error("create SIM line", slog.String("error", err.Error()))
			http.Error(w, "could not create line", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusCreated, line)
}

func (h *Handler) listLines(w http.ResponseWriter, r *http.Request) {
	principal, ok := identityPrincipal(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	deviceID := r.PathValue("deviceID")
	if _, err := h.devices.Get(r.Context(), principal, deviceID); errors.Is(err, device.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		h.logger.Error("verify line inventory owner", slog.String("error", err.Error()))
		http.Error(w, "could not list lines", http.StatusInternalServerError)
		return
	}
	lines, err := h.lines.ListLines(r.Context(), principal, deviceID)
	if err != nil {
		h.logger.Error("list SIM lines", slog.String("error", err.Error()))
		http.Error(w, "could not list lines", http.StatusInternalServerError)
		return
	}
	if lines == nil {
		lines = []device.Line{}
	}
	writeJSON(w, http.StatusOK, lineListResponse{Lines: lines})
}

func (h *Handler) updateLine(w http.ResponseWriter, r *http.Request) {
	principal, ok := identityPrincipal(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req updateLineRequest
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	line, err := h.lines.SetLineStatus(r.Context(), principal, r.PathValue("deviceID"), r.PathValue("lineID"), device.LineStatus(strings.TrimSpace(req.Status)))
	if err != nil {
		switch {
		case errors.Is(err, device.ErrInvalidInput):
			http.Error(w, "invalid line status", http.StatusBadRequest)
		case errors.Is(err, device.ErrLineNotFound), errors.Is(err, device.ErrNotFound):
			http.NotFound(w, r)
		default:
			h.logger.Error("update SIM line", slog.String("error", err.Error()))
			http.Error(w, "could not update line", http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, http.StatusOK, line)
}

func identityPrincipal(r *http.Request) (string, bool) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok || strings.TrimSpace(principal.AccountID) == "" {
		return "", false
	}
	return principal.AccountID, true
}
