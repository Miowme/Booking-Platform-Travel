package service

import (
	"booking-platform/analytics-service/internal/dto"
	"booking-platform/analytics-service/internal/repository"
	"context"
	"math"
)

type AnalyticsService interface {
	GetBookingsAnalytics(ctx context.Context) (*dto.BookingAnalyticsResponse, error)
	GetRevenueAnalytics(ctx context.Context) (*dto.RevenueAnalyticsResponse, error)
	GetPopularAnalytics(ctx context.Context) (*dto.PopularAnalyticsResponse, error)
}

type analyticsService struct {
	repo repository.AnalyticsRepository
}

func NewAnalyticsService(repo repository.AnalyticsRepository) AnalyticsService {
	return &analyticsService{repo: repo}
}

func (s *analyticsService) GetBookingsAnalytics(ctx context.Context) (*dto.BookingAnalyticsResponse, error) {
	total, success, cancelled, failed, err := s.repo.GetStatusCounts(ctx)
	if err != nil {
		return nil, err
	}

	perDay, err := s.repo.GetBookingsPerDay(ctx)
	if err != nil {
		return nil, err
	}

	perMonth, err := s.repo.GetBookingsPerMonth(ctx)
	if err != nil {
		return nil, err
	}

	var conversion float64
	if total > 0 {
		rate := (float64(success) / float64(total)) * 100
		conversion = math.Round(rate*100) / 100
	}

	return &dto.BookingAnalyticsResponse{
		TotalBookings:      total,
		SuccessfulBookings: success,
		CancelledBookings:  cancelled,
		FailedBookings:     failed,
		ConversionRate:     conversion,
		BookingsPerDay:     perDay,
		BookingsPerMonth:   perMonth,
	}, nil
}

func (s *analyticsService) GetRevenueAnalytics(ctx context.Context) (*dto.RevenueAnalyticsResponse, error) {
	totalRevenue, err := s.repo.GetTotalRevenue(ctx)
	if err != nil {
		return nil, err
	}

	perDay, err := s.repo.GetBookingsPerDay(ctx)
	if err != nil {
		return nil, err
	}

	perMonth, err := s.repo.GetBookingsPerMonth(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.RevenueAnalyticsResponse{
		TotalRevenue:    totalRevenue,
		RevenuePerDay:   perDay,
		RevenuePerMonth: perMonth,
	}, nil
}

func (s *analyticsService) GetPopularAnalytics(ctx context.Context) (*dto.PopularAnalyticsResponse, error) {
	topFlights, err := s.repo.GetTopByBookingType(ctx, "FLIGHT", 5)
	if err != nil {
		return nil, err
	}

	topHotels, err := s.repo.GetTopByBookingType(ctx, "HOTEL", 5)
	if err != nil {
		return nil, err
	}

	var mostFlight *dto.PopularInventoryItem
	if len(topFlights) > 0 {
		item := topFlights[0]
		mostFlight = &item
	}

	var mostHotel *dto.PopularInventoryItem
	if len(topHotels) > 0 {
		item := topHotels[0]
		mostHotel = &item
	}

	return &dto.PopularAnalyticsResponse{
		MostBookedFlight: mostFlight,
		MostBookedHotel:  mostHotel,
		TopFlights:       topFlights,
		TopHotels:        topHotels,
	}, nil
}