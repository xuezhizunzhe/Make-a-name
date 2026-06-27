// Package router 注册 URL → handler 映射。
package router

import (
	"makeaname/handler"
	"makeaname/middleware"

	"github.com/gin-gonic/gin"
)

// Setup 装配路由。
func Setup(h *handler.Handler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"code": 0, "msg": "ok"})
	})
	api.POST("/login", h.Login)

	// 需鉴权
	authed := api.Group("")
	authed.Use(middleware.Auth(h.Cfg.TokenSecret))
	authed.GET("/questions", h.Questions)
	authed.POST("/divine", h.Divine)
	authed.POST("/divine/reroll", h.Divine)
	authed.GET("/history", h.History)

	return r
}
