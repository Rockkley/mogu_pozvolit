package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mogu_pozvolit/internal/config"
	authUC "mogu_pozvolit/internal/domain/usecase/auth"
	itemlistUC "mogu_pozvolit/internal/domain/usecase/item_list"
	userUC "mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/fx"
	"mogu_pozvolit/internal/importer"
	"mogu_pozvolit/internal/importer/httpclient"
	ozonBrowser "mogu_pozvolit/internal/importer/providers/ozon/browser"
	"mogu_pozvolit/internal/importer/providers/wildberries"
	"mogu_pozvolit/internal/repository/sqlite"
	h "mogu_pozvolit/internal/transport/handlers"
	"mogu_pozvolit/pkg/email"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		log.Error("open db", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	// ── Repositories ──────────────────────────────────────────────────────────
	userRepo := sqlite.NewUserRepository(db)
	itemRepo := sqlite.NewItemRepository(db)
	sessionRepo := sqlite.NewSessionRepository(db)

	// ── Usecases ──────────────────────────────────────────────────────────────
	fxStore := fx.NewStore(db)
	fxSvc := fx.NewService(fxStore)

	users := userUC.New(userRepo)
	auth := authUC.New(userRepo, sessionRepo, cfg.SessionTTL)
	items := itemlistUC.New(itemRepo, userRepo, fxSvc)

	// ── Email ─────────────────────────────────────────────────────────────────
	var emailSender *email.Sender

	if cfg.SMTP != nil {
		emailSender = email.NewSender(config.SMTPConfig{
			Host:     cfg.SMTP.Host,
			Port:     cfg.SMTP.Port,
			Username: cfg.SMTP.Username,
			Password: cfg.SMTP.Password,
			From:     cfg.SMTP.From,
			TLSMode:  cfg.SMTP.TLSMode,
		}, log)
		log.Info("email sender configured", "host", cfg.SMTP.Host, "port", cfg.SMTP.Port, "username", cfg.SMTP.Username, "password", cfg.SMTP.Password)
	} else {
		log.Warn("SMTP_HOST not set — password reset emails will be logged, not sent")
	}

	// ── Scraper ───────────────────────────────────────────────────────────────
	importHTTP := httpclient.New(20 * time.Second)

	ozonProv, _, browserCleanup := ozonBrowser.New()
	defer browserCleanup()

	importerSvc := importer.New(
		ozonProv,
		wildberries.New(importHTTP),
	)

	// ── Transport ─────────────────────────────────────────────────────────────
	appHandlers := h.NewHandlers(
		h.NewUserHandlers(users, emailSender, log),
		h.NewAuthHandlers(auth, log),
		h.NewItemHandlers(items, importerSvc, log),
		importerSvc,
	)

	router := h.NewRouter(ctx, appHandlers, auth)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// ── Background FX refresh ─────────────────────────────────────────────────
	go func() {
		if err := fxSvc.RefreshKnownRates(context.Background(), "RUB"); err != nil {
			log.Warn("initial fx rates refresh", "err", err)
		}

		ticker := time.NewTicker(12 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := fxSvc.RefreshKnownRates(context.Background(), "RUB"); err != nil {
					log.Warn("scheduled fx rates refresh", "err", err)
				}
			}
		}
	}()

	// ── Background session cleanup ────────────────────────────────────────────
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err = sessionRepo.DeleteExpiredSessions(context.Background()); err != nil {
					log.Error("cleanup expired sessions", "err", err)
				}
			}
		}
	}()

	go func() {
		log.Info("server starting", "addr", cfg.HTTPAddr)
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err = srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
		os.Exit(1)
	}

	log.Info("server stopped")
}
