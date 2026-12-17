package main

import (
	"log/slog"
	"os"

	"ares-layout/internal/biz"
	"ares-layout/internal/conf"
	"ares-layout/internal/data"
	"ares-layout/internal/handler"
	"ares-layout/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := conf.LoadBootstrap()
	if err != nil {
		return err
	}

	d, cleanup, err := data.NewData(cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	queries := data.NewQueries(d)
	userRepo := data.NewUserRepo(queries, d.Redis)
	userUsecase := biz.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	app := server.NewHTTPServer(userHandler)
	return app.Run(cfg.Server.Port)
}
