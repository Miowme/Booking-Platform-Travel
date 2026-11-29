package handler

import (
	"booking-platform/analytics-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	svc service.AnalyticsService
}

func NewAnalyticsHandler(svc service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) Bookings(c *gin.Context) {
	res, err := h.svc.GetBookingsAnalytics(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load booking analytics"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AnalyticsHandler) Revenue(c *gin.Context) {
	res, err := h.svc.GetRevenueAnalytics(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load revenue analytics"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AnalyticsHandler) Popular(c *gin.Context) {
	res, err := h.svc.GetPopularAnalytics(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load popular analytics"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}