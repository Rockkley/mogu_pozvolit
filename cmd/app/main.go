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

	// ── Scraper ──────────────────────────────────────────────────────────────
	importHTTP := httpclient.New(20 * time.Second)

	// Браузерный провайдер для Ozon (обходит антибот-защиту)
	ozonProv, _, browserCleanup := ozonBrowser.New()
	defer browserCleanup() // освободим ресурсы браузера при выходе

	importerSvc := importer.New(
		ozonProv,                    // Ozon через chromedp
		wildberries.New(importHTTP), // Wildberries пока через HTTP
	)

	// ── Transport ─────────────────────────────────────────────────────────────
	appHandlers := h.NewHandlers(
		h.NewUserHandlers(users, log),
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

	// ── Фоновая очистка истёкших сессий ──────────────────────────────────────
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
