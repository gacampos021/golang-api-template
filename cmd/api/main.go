package main

import (
	"context"
	"log"
	"time"

	"study-api/internal/config"
	"study-api/internal/database"
	"study-api/internal/handler"
	"study-api/internal/middleware"
	"study-api/internal/repository"
	"study-api/internal/routes"
	"study-api/internal/service"
	"study-api/pkg/token"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	client, err := database.Connect(ctx, cfg.MongoURI)
	cancel()
	if err != nil {
		log.Fatalf("connect mongodb: %v", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(cfg.MongoDatabase)
	tokens := &token.Manager{Secret: []byte(cfg.JWTSecret), TTL: 24 * time.Hour}

	userRepo := &repository.UserRepository{Coll: db.Collection("users")}
	userService := &service.UserService{Repo: userRepo}
	authService := &service.AuthService{Repo: userRepo, Tokens: tokens}

	middleware.Init(tokens)

	r := gin.Default()
	routes.RegisterAuthRoutes(r, &handler.AuthHandler{Svc: authService})
	routes.RegisterUserRoutes(r, &handler.UserHandler{Svc: userService})

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
