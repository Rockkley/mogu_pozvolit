package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
	"time"
)

// ---------- Application ----------

const (
	defaultHTTPAddr     = ":8080"
	defaultDBPath       = "./mogu_pozvolit.db"
	defaultReadTimeout  = 10 * time.Second
	defaultWriteTimeout = 30 * time.Second
	defaultIdleTimeout  = 120 * time.Second
	defaultSessionTTL   = 24 * time.Hour
)

type Config struct {
	HTTPAddr     string
	DBPath       string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	SessionTTL   time.Duration
	SMTP         *SMTPConfig
	// TelegramBotToken is the secret HTTP API token used to verify Login Widget
	// HMAC-SHA256 signatures. Never exposed to the frontend.
	// Set via TELEGRAM_BOT_TOKEN env var. Leave empty to disable Telegram auth.
	TelegramBotToken string
	// TelegramBotUsername is the public @handle of the bot (without "@").
	// Returned to the frontend via GET /api/config to render the Login Widget.
	// Set via TELEGRAM_BOT_USERNAME env var.
	TelegramBotUsername string
}

type SMTPConfig struct {
	Host     string `env:"SMTP_HOST"     env-required:"true"`
	Port     int    `env:"SMTP_PORT"     env-default:"587"`
	Username string `env:"SMTP_USER"     env-required:"true"`
	Password string `env:"SMTP_PASSWORD"     env-required:"true"`
	From     string `env:"SMTP_FROM"     env-required:"true"`
	AppName  string `env:"APP_NAME"      env-default:"moguPozvolit"`
	TLSMode  string // "starttls" (default) or "tls"
}

// Load reads the application configuration from environment variables.
func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system env vars")
	}
	cfg := Config{
		HTTPAddr:     defaultHTTPAddr,
		DBPath:       defaultDBPath,
		ReadTimeout:  defaultReadTimeout,
		WriteTimeout: defaultWriteTimeout,
		IdleTimeout:  defaultIdleTimeout,
		SessionTTL:   defaultSessionTTL,
	}

	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("SESSION_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.SessionTTL = d
		}
	}

	cfg.TelegramBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	cfg.TelegramBotUsername = os.Getenv("TELEGRAM_BOT_USERNAME")

	if smtp := loadSMTP(); smtp != nil {
		cfg.SMTP = smtp
	}

	return cfg
}

// loadSMTP reads SMTP_* variables and returns a filled SMTPConfig if the
// host is set. Otherwise it returns nil (SMTP disabled).
func loadSMTP() *SMTPConfig {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return nil
	}

	port := 587
	if v := os.Getenv("SMTP_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			port = n
		}
	}

	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("SMTP_FROM")
	appName := os.Getenv("APP_NAME")

	if appName == "" {
		appName = "moguPozvolit"
	}

	tlsMode := os.Getenv("SMTP_TLS_MODE")

	if tlsMode == "" {
		tlsMode = "starttls"
	}

	return &SMTPConfig{
		Host:     host,
		Port:     port,
		Username: user,
		Password: pass,
		From:     from,
		AppName:  appName,
		TLSMode:  tlsMode,
	}
}
