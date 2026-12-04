package routes

import (
	"study-api/internal/handler"
	"study-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.Engine, h *handler.UserHandler) {
	r := router.Group("/users")
	r.POST("", h.Create)

	r.Use(middleware.AdminAuth())
	{
		r.GET("", h.List)
		r.GET("/:id", h.Get)
		r.POST("/:id", h.Update)
		r.DELETE("/:id", h.Delete)
	}
}
