package v1

import (
	"encoding/json"
	"net/http"

	"go-backend/internal/config"
	"go-backend/internal/platform"
)

type HealthHandler struct {
	config config.Config
}

func NewHealthHandler(cfg config.Config) HealthHandler {
	return HealthHandler{config: cfg}
}

func (h HealthHandler) Root(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": h.config.AppName,
	})
}

func (h HealthHandler) V1(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"version":  "v1",
		"platform": platform.Name(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
