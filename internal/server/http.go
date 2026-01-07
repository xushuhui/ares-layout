package server

import (
	"ares-layout/internal/handler"

	"github.com/xushuhui/ares"
)

func NewHTTPServer(userHandler *handler.UserHandler) *ares.Ares {
	app := ares.Default()

	api := app.Group("/api")
	// 创建用户
	api.POST("/users", userHandler.Create)
	// 获取用户列表
	api.GET("/users", userHandler.List)
	// 获取用户详情
	api.GET("/users/{id}", userHandler.Get)
	// 更新用户
	api.PUT("/users/{id}", userHandler.Update)
	// 删除用户
	api.DELETE("/users/{id}", userHandler.Delete)

	return app
}
