package main

import (
	"log/slog"
	"net/http"
	"os"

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

	h := transport.NewHandlers(log, userUC, itemUC, fxSvc)
	r := transport.NewRouter(log, h)

	log.Info("listening", "addr", cfg.HTTPAddr)

	if err = http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Error("server", "err", err)
		os.Exit(1)
	}
}
