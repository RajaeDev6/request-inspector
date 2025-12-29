package config

import (
	"os"
)

type Config struct {
	Port       string
	DatabaseURL string
	MaxBodySize int64
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/request_inspector?sslmode=disable"
	}

	maxBodySize := int64(10 * 1024 * 1024) // 10MB default
	if size := os.Getenv("MAX_BODY_SIZE"); size != "" {
		// Simple parsing, can be enhanced
		maxBodySize = 10 * 1024 * 1024
	}

	return &Config{
		Port:        port,
		DatabaseURL: databaseURL,
		MaxBodySize: maxBodySize,
	}
}

