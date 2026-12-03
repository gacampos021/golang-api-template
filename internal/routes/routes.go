package routes

import (
	"study-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, users *handler.UserHandler, auth *handler.AuthHandler, requireAuth gin.HandlerFunc) {
	r.POST("/login", auth.Login)

	group := r.Group("/users")
	group.POST("", users.Create)

	protected := group.Group("", requireAuth)
	protected.GET("", users.List)
	protected.GET("/:id", users.Get)
	protected.POST("/:id", users.Update)
	protected.DELETE("/:id", users.Delete)
}
