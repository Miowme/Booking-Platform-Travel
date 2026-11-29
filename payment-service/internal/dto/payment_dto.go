package dto

import (
	"booking-platform/payment-service/internal/model"
	"time"

	"github.com/google/uuid"
)

type CreatePaymentRequest struct {
	BookingID      uuid.UUID `json:"booking_id" binding:"required"`
	Amount         float64   `json:"amount" binding:"required,gt=0"`
	Method         string    `json:"method" binding:"required"`
	IdempotencyKey string    `json:"idempotency_key"`
	SimulateMode   string    `json:"simulate_mode"` // SUCCESS | FAILED | TIMEOUT (opsional, default SUCCESS)
}

type PaymentResponse struct {
	PaymentID      uuid.UUID          `json:"payment_id"`
	BookingID      uuid.UUID          `json:"booking_id"`
	IdempotencyKey string             `json:"idempotency_key"`
	Amount         float64            `json:"amount"`
	Method         string             `json:"method"`
	Status         model.PaymentStatus `json:"status"`
	BookingStatus  string             `json:"booking_status,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}