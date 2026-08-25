package config

import "os"

type Config struct {
	AppName string
	Env     string
	Host    string
	Port    string
}

func Load() Config {
	return Config{
		AppName: getEnv("APP_NAME", "go-backend"),
		Env:     getEnv("APP_ENV", "development"),
		Host:    getEnv("APP_HOST", "127.0.0.1"),
		Port:    getEnv("APP_PORT", "8080"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
