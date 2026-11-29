package main

import (
	"booking-platform/payment-service/internal/handler"
	"booking-platform/payment-service/internal/model"
	"booking-platform/payment-service/internal/repository"
	"booking-platform/payment-service/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("PAYMENT_DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")
	appPort := os.Getenv("PAYMENT_PORT")
	if appPort == "" {
		appPort = "8084"
	}
	bookingURL := os.Getenv("BOOKING_SERVICE_URL")
	if bookingURL == "" {
		bookingURL = "http://localhost:8083"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}
	if err := db.AutoMigrate(&model.Payment{}); err != nil {
		log.Fatalf("db migrate error: %v", err)
	}

	repo := repository.NewPaymentRepository(db)
	svc := service.NewPaymentService(repo, bookingURL)
	h := handler.NewPaymentHandler(svc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "payment-service"})
	})

	api := r.Group("/api/v1")
	{
		api.POST("/payments", h.CreatePayment)
		api.GET("/payments/:payment_id", h.GetPayment)
	}

	log.Printf("Payment service running on :%s", appPort)
	if err := r.Run(":" + appPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}