package routes

import (
	"study-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(router *gin.Engine, h *handler.AuthHandler) {
	router.POST("/login", h.Login)
}
