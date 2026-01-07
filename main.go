package main

import (
	"ares-layout/internal/biz"
	"ares-layout/internal/conf"
	"ares-layout/internal/data"
	"ares-layout/internal/handler"
	"ares-layout/internal/server"
	"log"
)

func main() {
	cfg := conf.LoadBootstrap()

	d, cleanup, err := data.NewData(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	queries := data.NewQueries(d)
	userRepo := data.NewUserRepo(queries, d.Redis)
	userUsecase := biz.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	app := server.NewHTTPServer(userHandler)
	app.Run(cfg.Server.Port)
}
