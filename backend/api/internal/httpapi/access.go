package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/digimo82/clonet/backend/api/internal/identity"
)

type accessRepository interface {
	ListAccessible(context.Context, string) ([]device.AccessibleDevice, error)
}

func (h *Handler) listAccessible(w http.ResponseWriter, r *http.Request) {
	principal, ok := identity.PrincipalFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	repo, ok := h.devices.(accessRepository)
	if !ok {
		http.Error(w, "access listing unavailable", http.StatusServiceUnavailable)
		return
	}
	items, err := repo.ListAccessible(r.Context(), principal.AccountID)
	if err != nil {
		h.logger.Error("list accessible gateways", slog.String("error", err.Error()))
		http.Error(w, "could not list accessible gateways", http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []device.AccessibleDevice{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"devices": items})
}
