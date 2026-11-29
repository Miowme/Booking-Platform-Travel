package repository

import (
	"booking-platform/analytics-service/internal/dto"
	"context"
	"errors"

	"gorm.io/gorm"
)

type AnalyticsRepository interface {
	GetStatusCounts(ctx context.Context) (total, success, cancelled, failed int64, err error)
	GetBookingsPerDay(ctx context.Context) ([]dto.TimeSeriesPoint, error)
	GetBookingsPerMonth(ctx context.Context) ([]dto.TimeSeriesPoint, error)
	GetTotalRevenue(ctx context.Context) (float64, error)
	GetTopByBookingType(ctx context.Context, bookingType string, limit int) ([]dto.PopularInventoryItem, error)
}

type analyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) GetStatusCounts(ctx context.Context) (int64, int64, int64, int64, error) {
	type row struct {
		Status string
		Cnt    int64
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("bookings").
		Select("status, COUNT(*) AS cnt").
		Group("status").
		Scan(&rows).Error
	if err != nil {
		return 0, 0, 0, 0, err
	}

	var total, success, cancelled, failed int64
	for _, item := range rows {
		total += item.Cnt
		switch item.Status {
		case "CONFIRMED", "PAID":
			success += item.Cnt
		case "CANCELLED":
			cancelled += item.Cnt
		case "FAILED", "EXPIRED":
			failed += item.Cnt
		}
	}

	return total, success, cancelled, failed, nil
}

func (r *analyticsRepository) GetBookingsPerDay(ctx context.Context) ([]dto.TimeSeriesPoint, error) {
	var points []dto.TimeSeriesPoint
	err := r.db.WithContext(ctx).
		Table("bookings").
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') AS period, COUNT(*) AS booking_count, COALESCE(SUM(CASE WHEN status IN ('CONFIRMED','PAID') THEN price ELSE 0 END), 0) AS revenue").
		Group("TO_CHAR(created_at, 'YYYY-MM-DD')").
		Order("period ASC").
		Scan(&points).Error
	return points, err
}

func (r *analyticsRepository) GetBookingsPerMonth(ctx context.Context) ([]dto.TimeSeriesPoint, error) {
	var points []dto.TimeSeriesPoint
	err := r.db.WithContext(ctx).
		Table("bookings").
		Select("TO_CHAR(created_at, 'YYYY-MM') AS period, COUNT(*) AS booking_count, COALESCE(SUM(CASE WHEN status IN ('CONFIRMED','PAID') THEN price ELSE 0 END), 0) AS revenue").
		Group("TO_CHAR(created_at, 'YYYY-MM')").
		Order("period ASC").
		Scan(&points).Error
	return points, err
}

func (r *analyticsRepository) GetTotalRevenue(ctx context.Context) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).
		Table("bookings").
		Where("status IN ?", []string{"CONFIRMED", "PAID"}).
		Select("COALESCE(SUM(price), 0)").
		Scan(&total).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	return total, err
}

func (r *analyticsRepository) GetTopByBookingType(ctx context.Context, bookingType string, limit int) ([]dto.PopularInventoryItem, error) {
	var items []dto.PopularInventoryItem
	err := r.db.WithContext(ctx).
		Table("bookings").
		Select("inventory_id, booking_type, COUNT(*) AS booking_count, COALESCE(SUM(CASE WHEN status IN ('CONFIRMED','PAID') THEN price ELSE 0 END), 0) AS total_revenue").
		Where("booking_type = ? AND status IN ?", bookingType, []string{"CONFIRMED", "PAID"}).
		Group("inventory_id, booking_type").
		Order("booking_count DESC, total_revenue DESC").
		Limit(limit).
		Scan(&items).Error
	return items, err
}