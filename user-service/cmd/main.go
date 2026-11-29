package main

import (
	"booking-platform/services/user-service/internal/config"
	"booking-platform/services/user-service/internal/database"
	"booking-platform/services/user-service/internal/handler"
	"booking-platform/services/user-service/internal/middleware"
	"booking-platform/services/user-service/internal/repository"
	"booking-platform/services/user-service/internal/service"
	"booking-platform/services/user-service/pkg/jwt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	jwtManager := jwt.NewManager(cfg.JWTSecret, cfg.JWTExpiresHours)
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, jwtManager)
	userHandler := handler.NewUserHandler(authService)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "user-service"})
	})

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		profile := api.Group("/profile")
		profile.Use(middleware.JWTAuth(jwtManager))
		{
			profile.GET("", userHandler.GetProfile)
			profile.PUT("", userHandler.UpdateProfile)
		}
	}

	addr := ":" + cfg.AppPort
	if cfg.AppPort == "" {
		addr = ":8081"
	}

	log.Printf("User service running on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}