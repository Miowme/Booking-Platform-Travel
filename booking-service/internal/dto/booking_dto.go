package dto

import (
	"booking-platform/booking-service/internal/model"
	"time"

	"github.com/google/uuid"
)

type CreateBookingRequest struct {
	UserID      uuid.UUID        `json:"user_id" binding:"required"`
	InventoryID uuid.UUID        `json:"inventory_id" binding:"required"`
	BookingType model.BookingType `json:"booking_type" binding:"required,oneof=FLIGHT HOTEL"`
	Quantity    int              `json:"quantity" binding:"required,min=1"`
	Price       float64          `json:"price" binding:"required,gt=0"`
	AutoHold    bool             `json:"auto_hold"`
}

type TransitionStatusRequest struct {
	Status        model.BookingStatus `json:"status" binding:"required"`
	PaymentStatus *model.PaymentStatus `json:"payment_status,omitempty"`
}

type BookingResponse struct {
	BookingID      uuid.UUID          `json:"booking_id"`
	UserID         uuid.UUID          `json:"user_id"`
	InventoryID    uuid.UUID          `json:"inventory_id"`
	BookingType    model.BookingType  `json:"booking_type"`
	Quantity       int                `json:"quantity"`
	Price          float64            `json:"price"`
	Status         model.BookingStatus `json:"status"`
	HoldExpiration *time.Time         `json:"hold_expiration,omitempty"`
	PaymentStatus  model.PaymentStatus `json:"payment_status"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}