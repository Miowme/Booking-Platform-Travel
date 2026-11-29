package handler

import (
	"booking-platform/inventory-service/internal/dto"
	"booking-platform/inventory-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	searchService service.SearchService
}

func NewSearchHandler(searchService service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

func (h *SearchHandler) SearchFlights(c *gin.Context) {
	var filter dto.FlightSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.searchService.SearchFlights(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search flights"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SearchHandler) SearchHotels(c *gin.Context) {
	var filter dto.HotelSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.searchService.SearchHotels(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search hotels"})
		return
	}

	c.JSON(http.StatusOK, res)
}