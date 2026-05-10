package config

import "os"

type Config struct {
	HTTPAddr string
	DBPath   string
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
		HTTPAddr: addr,
		DBPath:   dbPath,
	}
}
