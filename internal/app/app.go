package app

import (
	"fmt"
	"net/http"

	"go-backend/internal/config"
	apphttp "go-backend/internal/http/router"
	"go-backend/internal/platform"
)

type App struct {
	config config.Config
	server *http.Server
}

func New(cfg config.Config) *App {
	handler := apphttp.New(cfg)

	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: platform.ReadHeaderTimeout(),
	}

	return &App{
		config: cfg,
		server: server,
	}
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}
