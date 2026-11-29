package service

import (
	"booking-platform/payment-service/internal/dto"
	"booking-platform/payment-service/internal/model"
	"booking-platform/payment-service/internal/repository"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrIdempotencyKeyRequired = errors.New("idempotency key is required")

type PaymentService interface {
	ProcessPayment(ctx context.Context, req dto.CreatePaymentRequest) (*dto.PaymentResponse, error)
	GetPayment(ctx context.Context, paymentID uuid.UUID) (*dto.PaymentResponse, error)
}

type paymentService struct {
	repo              repository.PaymentRepository
	bookingServiceURL string
	httpClient        *http.Client
}

func NewPaymentService(repo repository.PaymentRepository, bookingServiceURL string) PaymentService {
	return &paymentService{
		repo:              repo,
		bookingServiceURL: strings.TrimRight(bookingServiceURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (s *paymentService) ProcessPayment(ctx context.Context, req dto.CreatePaymentRequest) (*dto.PaymentResponse, error) {
	key := strings.TrimSpace(req.IdempotencyKey)
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}

	existing, err := s.repo.FindByIdempotencyKey(ctx, key)
	if err == nil {
		bookingStatus := ""
		if existing.Status == model.PaymentStatusSuccess {
			bookingStatus, _ = s.notifyBookingPaymentSuccess(ctx, existing.BookingID)
		}
		resp := toPaymentResponse(existing, bookingStatus)
		return &resp, nil
	}
	if !errors.Is(err, repository.ErrPaymentNotFound) {
		return nil, err
	}

	mode := strings.ToUpper(strings.TrimSpace(req.SimulateMode))
	if mode == "" {
		mode = "SUCCESS"
	}

	var status model.PaymentStatus
	switch mode {
	case "SUCCESS":
		status = model.PaymentStatusSuccess
	case "FAILED":
		status = model.PaymentStatusFailed
	case "TIMEOUT", "EXPIRED":
		status = model.PaymentStatusExpired
	default:
		status = model.PaymentStatusFailed
	}

	payment := &model.Payment{
		BookingID:      req.BookingID,
		IdempotencyKey: key,
		Amount:         req.Amount,
		Method:         req.Method,
		Status:         status,
		SimulatedMode:  mode,
	}

	if err := s.repo.Create(ctx, payment); err != nil {
		// Jika terjadi concurrent duplicate key, ambil data yang sudah tersimpan
		if dup, findErr := s.repo.FindByIdempotencyKey(ctx, key); findErr == nil {
			resp := toPaymentResponse(dup, "")
			return &resp, nil
		}
		return nil, err
	}

	bookingStatus := ""
	if payment.Status == model.PaymentStatusSuccess {
		bookingStatus, err = s.notifyBookingPaymentSuccess(ctx, payment.BookingID)
		if err != nil {
			return nil, fmt.Errorf("payment succeeded but failed to confirm booking: %w", err)
		}
	} else {
		_ = s.notifyBookingPaymentFailed(ctx, payment.BookingID)
	}

	resp := toPaymentResponse(payment, bookingStatus)
	return &resp, nil
}

func (s *paymentService) GetPayment(ctx context.Context, paymentID uuid.UUID) (*dto.PaymentResponse, error) {
	p, err := s.repo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	resp := toPaymentResponse(p, "")
	return &resp, nil
}

func (s *paymentService) notifyBookingPaymentSuccess(ctx context.Context, bookingID uuid.UUID) (string, error) {
	url := fmt.Sprintf("%s/api/v1/bookings/%s/payment-success", s.bookingServiceURL, bookingID.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("booking-service returned status %d", resp.StatusCode)
	}

	var body struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return body.Data.Status, nil
}

func (s *paymentService) notifyBookingPaymentFailed(ctx context.Context, bookingID uuid.UUID) error {
	url := fmt.Sprintf("%s/api/v1/bookings/%s/payment-failed", s.bookingServiceURL, bookingID.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func toPaymentResponse(p *model.Payment, bookingStatus string) dto.PaymentResponse {
	return dto.PaymentResponse{
		PaymentID:      p.PaymentID,
		BookingID:      p.BookingID,
		IdempotencyKey: p.IdempotencyKey,
		Amount:         p.Amount,
		Method:         p.Method,
		Status:         p.Status,
		BookingStatus:  bookingStatus,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}