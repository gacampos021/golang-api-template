package routes

import (
	"study-api/internal/handler"
	"study-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.Engine, h *handler.UserHandler) {
	r := router.Group("/users")
	r.POST("", h.Create)

	r.Use(middleware.Auth())
	r.GET("", h.List)
	r.GET("/:id", h.Get)

	r.Use(middleware.AdminAuth())
	r.POST("/permission", h.ChangePermission)
}
