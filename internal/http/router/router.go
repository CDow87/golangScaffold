package router

import (
	"net/http"

	"go-backend/internal/config"
	v1 "go-backend/internal/http/handlers/v1"
)

func New(cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	health := v1.NewHealthHandler(cfg)

	mux.HandleFunc("GET /health", health.Root)
	mux.HandleFunc("GET /api/v1/health", health.V1)

	return mux
}
