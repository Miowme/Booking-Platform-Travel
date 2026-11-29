package service

import (
	"booking-platform/booking-service/internal/dto"
	"booking-platform/booking-service/internal/model"
	"booking-platform/booking-service/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidStateTransition = errors.New("invalid booking status transition")
	ErrHoldExpired            = errors.New("booking hold has expired")
)

type BookingService interface {
	CreateBooking(ctx context.Context, req dto.CreateBookingRequest) (*dto.BookingResponse, error)
	GetBooking(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error)
	TransitionStatus(ctx context.Context, id uuid.UUID, req dto.TransitionStatusRequest) (*dto.BookingResponse, error)
	MarkPaymentSuccessAndConfirm(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error)
	MarkPaymentFailed(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error)
}

type bookingService struct {
	repo        repository.BookingRepository
	holdMinutes int
}

func NewBookingService(repo repository.BookingRepository, holdMinutes int) BookingService {
	if holdMinutes <= 0 {
		holdMinutes = 10
	}
	return &bookingService{
		repo:        repo,
		holdMinutes: holdMinutes,
	}
}

func (s *bookingService) CreateBooking(ctx context.Context, req dto.CreateBookingRequest) (*dto.BookingResponse, error) {
	now := time.Now().UTC()
	status := model.BookingStatusPending
	var holdExp *time.Time

	if req.AutoHold {
		exp := now.Add(time.Duration(s.holdMinutes) * time.Minute)
		holdExp = &exp
		if !model.CanTransitionBookingStatus(model.BookingStatusPending, model.BookingStatusHeld) {
			return nil, ErrInvalidStateTransition
		}
		status = model.BookingStatusHeld
	}

	booking := &model.Booking{
		UserID:         req.UserID,
		InventoryID:    req.InventoryID,
		BookingType:    req.BookingType,
		Quantity:       req.Quantity,
		Price:          req.Price,
		Status:         status,
		HoldExpiration: holdExp,
		PaymentStatus:  model.PaymentStatusPending,
	}

	if err := s.repo.Create(ctx, booking); err != nil {
		return nil, err
	}

	resp := toBookingResponse(booking)
	return &resp, nil
}

func (s *bookingService) GetBooking(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error) {
	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toBookingResponse(booking)
	return &resp, nil
}

func (s *bookingService) TransitionStatus(ctx context.Context, id uuid.UUID, req dto.TransitionStatusRequest) (*dto.BookingResponse, error) {
	updated, err := s.repo.UpdateWithLock(ctx, id, func(b *model.Booking) error {
		now := time.Now().UTC()

		if b.Status == model.BookingStatusHeld && b.HoldExpiration != nil && now.After(*b.HoldExpiration) {
			if req.Status != model.BookingStatusExpired {
				if model.CanTransitionBookingStatus(b.Status, model.BookingStatusExpired) {
					b.Status = model.BookingStatusExpired
					b.PaymentStatus = model.PaymentStatusExpired
				}
				return fmt.Errorf("%w: from %s to %s", ErrHoldExpired, b.Status, req.Status)
			}
		}

		if !model.CanTransitionBookingStatus(b.Status, req.Status) {
			return fmt.Errorf("%w: from %s to %s", ErrInvalidStateTransition, b.Status, req.Status)
		}

		if req.Status == model.BookingStatusHeld && b.HoldExpiration == nil {
			exp := now.Add(time.Duration(s.holdMinutes) * time.Minute)
			b.HoldExpiration = &exp
		}

		b.Status = req.Status
		if req.PaymentStatus != nil {
			b.PaymentStatus = *req.PaymentStatus
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := toBookingResponse(updated)
	return &resp, nil
}

func (s *bookingService) MarkPaymentSuccessAndConfirm(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error) {
	updated, err := s.repo.UpdateWithLock(ctx, id, func(b *model.Booking) error {
		// Idempotent: jika sudah CONFIRMED dan payment SUCCESS, langsung sukses
		if b.Status == model.BookingStatusConfirmed && b.PaymentStatus == model.PaymentStatusSuccess {
			return nil
		}

		now := time.Now().UTC()
		if b.Status == model.BookingStatusHeld && b.HoldExpiration != nil && now.After(*b.HoldExpiration) {
			if model.CanTransitionBookingStatus(b.Status, model.BookingStatusExpired) {
				b.Status = model.BookingStatusExpired
				b.PaymentStatus = model.PaymentStatusExpired
			}
			return ErrHoldExpired
		}

		if b.Status == model.BookingStatusHeld {
			if !model.CanTransitionBookingStatus(b.Status, model.BookingStatusPaid) {
				return fmt.Errorf("%w: from %s to PAID", ErrInvalidStateTransition, b.Status)
			}
			b.Status = model.BookingStatusPaid
			b.PaymentStatus = model.PaymentStatusSuccess
		}

		if b.Status == model.BookingStatusPaid {
			if !model.CanTransitionBookingStatus(b.Status, model.BookingStatusConfirmed) {
				return fmt.Errorf("%w: from %s to CONFIRMED", ErrInvalidStateTransition, b.Status)
			}
			b.Status = model.BookingStatusConfirmed
			b.PaymentStatus = model.PaymentStatusSuccess
			return nil
		}

		return fmt.Errorf("%w: cannot confirm booking in status %s", ErrInvalidStateTransition, b.Status)
	})
	if err != nil {
		return nil, err
	}

	resp := toBookingResponse(updated)
	return &resp, nil
}

func (s *bookingService) MarkPaymentFailed(ctx context.Context, id uuid.UUID) (*dto.BookingResponse, error) {
	updated, err := s.repo.UpdateWithLock(ctx, id, func(b *model.Booking) error {
		if b.Status == model.BookingStatusConfirmed {
			return fmt.Errorf("%w: booking already CONFIRMED", ErrInvalidStateTransition)
		}
		b.PaymentStatus = model.PaymentStatusFailed
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := toBookingResponse(updated)
	return &resp, nil
}

func toBookingResponse(b *model.Booking) dto.BookingResponse {
	return dto.BookingResponse{
		BookingID:      b.BookingID,
		UserID:         b.UserID,
		InventoryID:    b.InventoryID,
		BookingType:    b.BookingType,
		Quantity:       b.Quantity,
		Price:          b.Price,
		Status:         b.Status,
		HoldExpiration: b.HoldExpiration,
		PaymentStatus:  b.PaymentStatus,
		CreatedAt:      b.CreatedAt,
		UpdatedAt:      b.UpdatedAt,
	}
}