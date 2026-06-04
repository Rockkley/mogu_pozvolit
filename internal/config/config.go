package config

import (
	"os"
	"time"
)

const defaultSessionTTL = 24 * time.Hour

type Config struct {
	HTTPAddr     string
	DBPath       string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	SessionTTL   time.Duration
}

func Load() Config {
	addr := os.Getenv("HTTP_ADDR")

	if addr == "" {
		addr = ":8080"
	}

	dbPath := os.Getenv("DB_PATH")

	if dbPath == "" {
		dbPath = "./mogu_pozvolit.db"
	}

	sessionTTL := defaultSessionTTL

	if v := os.Getenv("SESSION_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			sessionTTL = d
		}
	}

	return Config{
		HTTPAddr:     addr,
		DBPath:       dbPath,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		SessionTTL:   sessionTTL,
	}
}
