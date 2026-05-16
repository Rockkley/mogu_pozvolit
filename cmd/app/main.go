package main

import (
	"context"
	"errors"
	"log/slog"
	"mogu_pozvolit/internal/transport/handlers"
	handlersPack "mogu_pozvolit/internal/transport/handlers"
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
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := config.Load()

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
	auth := authUC.New(userRepo, sessionRepo)
	items := itemlistUC.New(itemRepo, userRepo, fxSvc)

	// ── Transport ─────────────────────────────────────────────────────────────

	authHandler := handlers.NewAuthHandlers(auth, log)
	userHandler := handlers.NewUserHandlers(users, log)
	itemHandler := handlers.NewItemHandlers(items, log)

	handlers := handlers.NewHandlers(log, *userHandler, *authHandler, *itemHandler)
	router := handlersPack.NewRouter(handlers, auth)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Background worker: remove expired sessions hourly so the sessions
	// table doesn't grow unbounded. Uses a separate context so it keeps
	// running until the signal arrives, not until the server closes.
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
