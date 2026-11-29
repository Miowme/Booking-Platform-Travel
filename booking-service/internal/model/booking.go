package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "PENDING"
	BookingStatusHeld      BookingStatus = "HELD"
	BookingStatusPaid      BookingStatus = "PAID"
	BookingStatusConfirmed BookingStatus = "CONFIRMED"
	BookingStatusCancelled BookingStatus = "CANCELLED"
	BookingStatusExpired   BookingStatus = "EXPIRED"
	BookingStatusFailed    BookingStatus = "FAILED"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "PENDING"
	PaymentStatusSuccess PaymentStatus = "SUCCESS"
	PaymentStatusFailed  PaymentStatus = "FAILED"
	PaymentStatusExpired PaymentStatus = "EXPIRED"
)

type BookingType string

const (
	BookingTypeFlight BookingType = "FLIGHT"
	BookingTypeHotel  BookingType = "HOTEL"
)

type Booking struct {
	BookingID      uuid.UUID     `gorm:"type:uuid;primaryKey" json:"booking_id"`
	UserID         uuid.UUID     `gorm:"type:uuid;index;not null" json:"user_id"`
	InventoryID    uuid.UUID     `gorm:"type:uuid;index;not null" json:"inventory_id"`
	BookingType    BookingType   `gorm:"type:varchar(20);not null" json:"booking_type"`
	Quantity       int           `gorm:"not null" json:"quantity"`
	Price          float64       `gorm:"type:numeric(14,2);not null" json:"price"`
	Status         BookingStatus `gorm:"type:varchar(20);index;not null" json:"status"`
	HoldExpiration *time.Time    `gorm:"index" json:"hold_expiration,omitempty"`
	PaymentStatus  PaymentStatus `gorm:"type:varchar(20);not null;default:'PENDING'" json:"payment_status"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

func (b *Booking) BeforeCreate(tx *gorm.DB) error {
	if b.BookingID == uuid.Nil {
		b.BookingID = uuid.New()
	}
	return nil
}

func CanTransitionBookingStatus(from, to BookingStatus) bool {
	if from == to {
		return true
	}

	switch from {
	case BookingStatusPending:
		return to == BookingStatusHeld || to == BookingStatusFailed || to == BookingStatusCancelled
	case BookingStatusHeld:
		return to == BookingStatusPaid || to == BookingStatusExpired || to == BookingStatusCancelled
	case BookingStatusPaid:
		return to == BookingStatusConfirmed || to == BookingStatusFailed
	case BookingStatusConfirmed, BookingStatusCancelled, BookingStatusExpired, BookingStatusFailed:
		return false
	default:
		return false
	}
}