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
	"mogu_pozvolit/internal/domain/usecase/item_list"
	"mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/fx"
	sqllite "mogu_pozvolit/internal/repository/sqllite"
	"mogu_pozvolit/internal/transport"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := config.Load()

	db, err := sqllite.Open(cfg.DBPath)

	if err != nil {
		log.Error("open db", "err", err)
		os.Exit(1)
	}

	defer db.Close()

	userRepo := sqllite.NewUserRepository(db)
	itemRepo := sqllite.NewItemRepository(db)
	userUC := user.NewUserUsecase(userRepo)
	fxSvc := fx.NewService()
	itemUC := item_list.NewItemListUsecase(itemRepo, userRepo, fxSvc)

	handler := transport.NewHandlers(log, userUC, itemUC, fxSvc)
	router := transport.NewRouter(log, handler)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		err = srv.ListenAndServe()
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Error("start server", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err = srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown server", "err", err)
		os.Exit(1)
	}
}
