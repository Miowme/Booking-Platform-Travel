package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "PENDING"
	PaymentStatusSuccess PaymentStatus = "SUCCESS"
	PaymentStatusFailed  PaymentStatus = "FAILED"
	PaymentStatusExpired PaymentStatus = "EXPIRED"
)

type SimulatedOutcome string

const (
	OutcomeSuccess PaymentStatus = "SUCCESS"
	OutcomeFailed  PaymentStatus = "FAILED"
	OutcomeTimeout PaymentStatus = "EXPIRED"
)

type Payment struct {
	PaymentID      uuid.UUID     `gorm:"type:uuid;primaryKey" json:"payment_id"`
	BookingID      uuid.UUID     `gorm:"type:uuid;index;not null" json:"booking_id"`
	IdempotencyKey string        `gorm:"type:varchar(120);uniqueIndex;not null" json:"idempotency_key"`
	Amount         float64       `gorm:"type:numeric(14,2);not null" json:"amount"`
	Method         string        `gorm:"type:varchar(40);not null" json:"method"`
	Status         PaymentStatus `gorm:"type:varchar(20);index;not null" json:"status"`
	SimulatedMode  string        `gorm:"type:varchar(20);not null;default:'SUCCESS'" json:"simulated_mode"` // SUCCESS, FAILED, TIMEOUT
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.PaymentID == uuid.Nil {
		p.PaymentID = uuid.New()
	}
	return nil
}