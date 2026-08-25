package main

import (
	"log"

	"go-backend/internal/app"
	"go-backend/internal/config"
)

func main() {
	cfg := config.Load()

	application := app.New(cfg)
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
