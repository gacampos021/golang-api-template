package routes

import (
	"study-api/auth"
	"study-api/services"

	"github.com/gin-gonic/gin"
)

func RegisterUsersRoutes(router *gin.Engine) {
	r := router.Group("/users")
	
	r.POST("/", services.CreateUser)
	r.Use(auth.AuthMiddleware())
	{
		r.GET("/", services.GetUsers)
		r.GET("/:id", services.GetUserById)
		r.POST("/:id", services.UpdateUser)
		r.DELETE("/:id", services.DeleteUser)
	}
}
