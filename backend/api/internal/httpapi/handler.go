package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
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

func NewHandler(logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	h := &Handler{logger: logger, mux: http.NewServeMux()}
	h.mux.HandleFunc("GET /healthz", h.health)
	h.mux.HandleFunc("GET /v1/meta", h.meta)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	h.mux.ServeHTTP(w, r)
	h.logger.Info("http request",
		"method", r.Method,
		"path", r.URL.Path,
		"duration_ms", time.Since(started).Milliseconds(),
	)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, response{Status: "ok"})
}

func (h *Handler) meta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, metadata{Name: "CLONET API", APIVersion: "v1"})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
