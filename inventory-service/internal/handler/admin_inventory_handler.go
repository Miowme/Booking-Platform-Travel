package handler

import (
	"booking-platform/inventory-service/internal/dto"
	"booking-platform/inventory-service/internal/repository"
	"booking-platform/inventory-service/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminInventoryHandler struct {
	svc service.AdminInventoryService
}

func NewAdminInventoryHandler(svc service.AdminInventoryService) *AdminInventoryHandler {
	return &AdminInventoryHandler{svc: svc}
}

func (h *AdminInventoryHandler) handleError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, repository.ErrInventoryNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidAvailabilityPayload):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": fallbackMsg})
	}
}

// Flights
func (h *AdminInventoryHandler) CreateFlight(c *gin.Context) {
	var req dto.CreateFlightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.CreateFlight(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err, "failed to create flight")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

func (h *AdminInventoryHandler) ListFlights(c *gin.Context) {
	res, err := h.svc.ListFlights(c.Request.Context())
	if err != nil {
		h.handleError(c, err, "failed to list flights")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) GetFlight(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetFlight(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, "failed to get flight")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) UpdateFlight(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdateFlightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdateFlight(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err, "failed to update flight")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) DeleteFlight(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteFlight(c.Request.Context(), id); err != nil {
		h.handleError(c, err, "failed to delete flight")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "flight deleted"})
}

// Hotels
func (h *AdminInventoryHandler) CreateHotel(c *gin.Context) {
	var req dto.CreateHotelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.CreateHotel(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err, "failed to create hotel")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

func (h *AdminInventoryHandler) ListHotels(c *gin.Context) {
	res, err := h.svc.ListHotels(c.Request.Context())
	if err != nil {
		h.handleError(c, err, "failed to list hotels")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) GetHotel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetHotel(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, "failed to get hotel")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) UpdateHotel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdateHotelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdateHotel(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err, "failed to update hotel")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) DeleteHotel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteHotel(c.Request.Context(), id); err != nil {
		h.handleError(c, err, "failed to delete hotel")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "hotel deleted"})
}

// Rooms
func (h *AdminInventoryHandler) CreateRoom(c *gin.Context) {
	var req dto.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.CreateRoom(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err, "failed to create room")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

func (h *AdminInventoryHandler) ListRooms(c *gin.Context) {
	res, err := h.svc.ListRooms(c.Request.Context())
	if err != nil {
		h.handleError(c, err, "failed to list rooms")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) GetRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetRoom(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, "failed to get room")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) UpdateRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdateRoom(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err, "failed to update room")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) DeleteRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteRoom(c.Request.Context(), id); err != nil {
		h.handleError(c, err, "failed to delete room")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "room deleted"})
}

// Seats
func (h *AdminInventoryHandler) CreateSeat(c *gin.Context) {
	var req dto.CreateSeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.CreateSeat(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err, "failed to create seat")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

func (h *AdminInventoryHandler) ListSeats(c *gin.Context) {
	res, err := h.svc.ListSeats(c.Request.Context())
	if err != nil {
		h.handleError(c, err, "failed to list seats")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) GetSeat(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetSeat(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, "failed to get seat")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) UpdateSeat(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdateSeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdateSeat(c.Request.Context(), id, req)
	if err != nil {
		h.handleError(c, err, "failed to update seat")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) DeleteSeat(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteSeat(c.Request.Context(), id); err != nil {
		h.handleError(c, err, "failed to delete seat")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "seat deleted"})
}

// Quick Price & Availability Updates: PATCH /api/v1/admin/inventory/:type/:id/price & /availability
func (h *AdminInventoryHandler) UpdatePrice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdatePrice(c.Request.Context(), c.Param("type"), id, req.Price)
	if err != nil {
		h.handleError(c, err, "failed to update price")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *AdminInventoryHandler) UpdateAvailability(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req dto.UpdateAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.UpdateAvailability(c.Request.Context(), c.Param("type"), id, req)
	if err != nil {
		h.handleError(c, err, "failed to update availability")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}