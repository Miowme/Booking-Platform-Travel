package main

import (
	"booking-platform/inventory-service/internal/cache"
	"booking-platform/inventory-service/internal/config"
	"booking-platform/inventory-service/internal/database"
	"booking-platform/inventory-service/internal/handler"
	"booking-platform/inventory-service/internal/repository"
	"booking-platform/inventory-service/internal/service"
	"context"
	"log"
	"net/http"
	"time"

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

	redisCache := cache.NewRedisCache(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, cfg.SearchCacheTTLSecond)
	pingCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := redisCache.Ping(pingCtx); err != nil {
		log.Printf("warning: redis ping failed (%v), continuing with DB fallback", err)
	} else {
		log.Println("Connected to Redis search cache")
	}

	repo := repository.NewInventoryRepository(db)
	searchService := service.NewSearchService(repo, redisCache)
	searchHandler := handler.NewSearchHandler(searchService)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "inventory-service"})
	})

	admin := r.Group("/api/v1/admin")
	admin.Use(middleware.RequireAuth(), middleware.RequireRole("ADMIN"))
	{
		admin.POST("/flights", adminHandler.CreateFlight)
		admin.GET("/flights", adminHandler.ListFlights)
		admin.GET("/flights/:id", adminHandler.GetFlight)
		admin.PUT("/flights/:id", adminHandler.UpdateFlight)
		admin.DELETE("/flights/:id", adminHandler.DeleteFlight)

		admin.POST("/hotels", adminHandler.CreateHotel)
		admin.GET("/hotels", adminHandler.ListHotels)
		admin.GET("/hotels/:id", adminHandler.GetHotel)
		admin.PUT("/hotels/:id", adminHandler.UpdateHotel)
		admin.DELETE("/hotels/:id", adminHandler.DeleteHotel)

		admin.POST("/rooms", adminHandler.CreateRoom)
		admin.GET("/rooms", adminHandler.ListRooms)
		admin.GET("/rooms/:id", adminHandler.GetRoom)
		admin.PUT("/rooms/:id", adminHandler.UpdateRoom)
		admin.DELETE("/rooms/:id", adminHandler.DeleteRoom)

		admin.POST("/seats", adminHandler.CreateSeat)
		admin.GET("/seats", adminHandler.ListSeats)
		admin.GET("/seats/:id", adminHandler.GetSeat)
		admin.PUT("/seats/:id", adminHandler.UpdateSeat)
		admin.DELETE("/seats/:id", adminHandler.DeleteSeat)

		admin.PATCH("/inventory/:type/:id/price", adminHandler.UpdatePrice)
		admin.PATCH("/inventory/:type/:id/availability", adminHandler.UpdateAvailability)
	}

	api := r.Group("/api/v1/search")
	{
		api.GET("/flights", searchHandler.SearchFlights)
		api.GET("/hotels", searchHandler.SearchHotels)
	}

	addr := ":" + cfg.AppPort
	log.Printf("Inventory search service running on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}