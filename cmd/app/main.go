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
	"mogu_pozvolit/internal/repository/sqlite"
	h "mogu_pozvolit/internal/transport/handlers"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := config.Load()

	// Signal-контекст создаётся первым — он передаётся в NewRouter,
	// чтобы горутина cleanup в rateLimiter корректно завершилась при shutdown.
	// Было: ctx = context.Background() здесь, а signal.NotifyContext — после NewRouter.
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
	fxSvc := fx.NewService()
	users := userUC.New(userRepo)
	auth := authUC.New(userRepo, sessionRepo, cfg.SessionTTL)
	items := itemlistUC.New(itemRepo, userRepo, fxSvc)

	// ── Transport ─────────────────────────────────────────────────────────────
	appHandlers := h.NewHandlers(
		h.NewUserHandlers(users, log),
		h.NewAuthHandlers(auth, log),
		h.NewItemHandlers(items, log),
	)
	// ctx — уже signal-контекст; rateLimiter goroutine завершится по SIGINT/SIGTERM.
	router := h.NewRouter(ctx, appHandlers, auth)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// ── Фоновая очистка истёкших сессий ──────────────────────────────────────
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := sessionRepo.DeleteExpiredSessions(context.Background()); err != nil {
					log.Error("cleanup expired sessions", "err", err)
				}
			}
		}
	}()

	go func() {
		log.Info("server starting", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
