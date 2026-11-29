package main

import (
	"booking-platform/booking-service/internal/handler"
	"booking-platform/booking-service/internal/model"
	"booking-platform/booking-service/internal/repository"
	"booking-platform/booking-service/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("BOOKING_DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")
	appPort := os.Getenv("BOOKING_PORT")
	if appPort == "" {
		appPort = "8083"
	}

	holdMinutes, err := strconv.Atoi(os.Getenv("HOLD_DURATION_MINUTES"))
	if err != nil || holdMinutes <= 0 {
		holdMinutes = 10
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}
	if err := db.AutoMigrate(&model.Booking{}); err != nil {
		log.Fatalf("db migrate error: %v", err)
	}

	repo := repository.NewBookingRepository(db)
	svc := service.NewBookingService(repo, holdMinutes)
	h := handler.NewBookingHandler(svc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "booking-service"})
	})

	api := r.Group("/api/v1/bookings")
	{
		api.POST("", h.Create)
		api.GET("/:booking_id", h.GetByID)
		api.PATCH("/:booking_id/status", h.TransitionStatus)
		api.POST("/:booking_id/payment-success", h.PaymentSuccess)
		api.POST("/:booking_id/payment-failed", h.PaymentFailed)
	}

	log.Printf("Booking service running on :%s", appPort)
	if err := r.Run(":" + appPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}