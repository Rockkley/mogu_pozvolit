package config

import (
	"os"
	"time"
)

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

	return Config{
		HTTPAddr:     addr,
		DBPath:       dbPath,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}
