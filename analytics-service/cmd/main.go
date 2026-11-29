package main

import (
	"booking-platform/analytics-service/internal/handler"
	"booking-platform/analytics-service/internal/repository"
	"booking-platform/analytics-service/internal/service"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type claimsPayload struct {
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func adminAuthMiddleware() gin.HandlerFunc {
	secret := []byte(os.Getenv("JWT_SECRET"))
	return func(c *gin.Context) {
		if len(secret) == 0 {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "JWT_SECRET not configured"})
			return
		}
		parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		claims, err := parseAndVerify(strings.TrimSpace(parts[1]), secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if !strings.EqualFold(claims.Role, "ADMIN") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin role required"})
			return
		}
		c.Next()
	}
}

func parseAndVerify(token string, secret []byte) (*claimsPayload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token")
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return nil, errors.New("invalid signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid payload")
	}
	var c claimsPayload
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, errors.New("invalid claims")
	}
	if c.Exp > 0 && time.Now().UTC().Unix() > c.Exp {
		return nil, errors.New("token expired")
	}
	return &c, nil
}

func main() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("ANALYTICS_DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")
	appPort := os.Getenv("ANALYTICS_PORT")
	if appPort == "" {
		appPort = "8085"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}

	repo := repository.NewAnalyticsRepository(db)
	svc := service.NewAnalyticsService(repo)
	h := handler.NewAnalyticsHandler(svc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "analytics-service"})
	})

	admin := r.Group("/api/v1/admin/analytics")
	admin.Use(adminAuthMiddleware())
	{
		admin.GET("/bookings", h.Bookings)
		admin.GET("/revenue", h.Revenue)
		admin.GET("/popular", h.Popular)
	}

	log.Printf("Analytics service running on :%s", appPort)
	if err := r.Run(":" + appPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}