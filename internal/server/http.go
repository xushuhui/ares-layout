package server

import (
	"ares-layout/internal/handler"

	"github.com/xushuhui/ares"
)

func NewHTTPServer(userHandler *handler.UserHandler) *ares.Ares {
	app := ares.Default()

	api := app.Group("/api")
	api.POST("/users", userHandler.Create)
	api.GET("/users", userHandler.List)
	api.GET("/users/{id}", userHandler.Get)
	api.PUT("/users/{id}", userHandler.Update)
	api.DELETE("/users/{id}", userHandler.Delete)

	return app
}
