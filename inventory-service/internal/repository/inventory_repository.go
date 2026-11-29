package repository

import (
	"booking-platform/inventory-service/internal/dto"
	"booking-platform/inventory-service/internal/model"
	"context"
	"strings"

	"gorm.io/gorm"
)

type InventoryRepository interface {
	SearchFlights(ctx context.Context, filter dto.FlightSearchFilter) ([]model.Flight, int64, error)
	SearchHotels(ctx context.Context, filter dto.HotelSearchFilter) ([]dto.HotelSearchItem, int64, error)
}

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) SearchFlights(ctx context.Context, f dto.FlightSearchFilter) ([]model.Flight, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.Flight{})

	if v := strings.ToUpper(strings.TrimSpace(f.Origin)); v != "" {
		q = q.Where("UPPER(origin) = ?", v)
	}
	if v := strings.ToUpper(strings.TrimSpace(f.Destination)); v != "" {
		q = q.Where("UPPER(destination) = ?", v)
	}
	if f.DepartureDate != "" {
		q = q.Where("departure_date = ?", f.DepartureDate)
	}
	if f.ReturnDate != "" {
		q = q.Where("return_date = ?", f.ReturnDate)
	}
	if v := strings.ToUpper(strings.TrimSpace(f.CabinClass)); v != "" {
		q = q.Where("UPPER(cabin_class) = ?", v)
	}
	if v := strings.TrimSpace(f.Airline); v != "" {
		q = q.Where("LOWER(airline) LIKE ?", "%"+strings.ToLower(v)+"%")
	}
	if f.MinPrice != nil {
		q = q.Where("price >= ?", *f.MinPrice)
	}
	if f.MaxPrice != nil {
		q = q.Where("price <= ?", *f.MaxPrice)
	}
	if f.MinRating != nil {
		q = q.Where("rating >= ?", *f.MinRating)
	}
	if f.PassengerCount > 0 {
		q = q.Where("available_seats >= ?", f.PassengerCount)
	} else if f.OnlyAvailable {
		q = q.Where("available_seats > 0")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch f.SortBy {
	case "price_asc":
		q = q.Order("price ASC")
	case "price_desc":
		q = q.Order("price DESC")
	case "rating_desc":
		q = q.Order("rating DESC, price ASC")
	default:
		q = q.Order("departure_time ASC")
	}

	offset := (f.Page - 1) * f.PageSize
	var flights []model.Flight
	if err := q.Limit(f.PageSize).Offset(offset).Find(&flights).Error; err != nil {
		return nil, 0, err
	}

	return flights, total, nil
}

func (r *inventoryRepository) SearchHotels(ctx context.Context, f dto.HotelSearchFilter) ([]dto.HotelSearchItem, int64, error) {
	q := r.db.WithContext(ctx).
		Table("hotels AS h").
		Select(`
			h.id AS hotel_id,
			h.name AS hotel_name,
			h.city,
			h.hotel_type,
			h.rating,
			h.address,
			hr.id AS room_id,
			hr.room_name,
			hr.max_guests,
			hr.price_per_night,
			hr.available_rooms
		`).
		Joins("JOIN hotel_rooms AS hr ON hr.hotel_id = h.id")

	if v := strings.TrimSpace(f.City); v != "" {
		q = q.Where("LOWER(h.city) LIKE ?", "%"+strings.ToLower(v)+"%")
	}
	if v := strings.ToUpper(strings.TrimSpace(f.HotelType)); v != "" {
		q = q.Where("UPPER(h.hotel_type) = ?", v)
	}
	if f.MinPrice != nil {
		q = q.Where("hr.price_per_night >= ?", *f.MinPrice)
	}
	if f.MaxPrice != nil {
		q = q.Where("hr.price_per_night <= ?", *f.MaxPrice)
	}
	if f.MinRating != nil {
		q = q.Where("h.rating >= ?", *f.MinRating)
	}
	if f.GuestCount > 0 {
		q = q.Where("hr.max_guests >= ?", f.GuestCount)
	}
	if f.RoomCount > 0 {
		q = q.Where("hr.available_rooms >= ?", f.RoomCount)
	} else if f.OnlyAvailable {
		q = q.Where("hr.available_rooms > 0")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch f.SortBy {
	case "price_asc":
		q = q.Order("hr.price_per_night ASC")
	case "price_desc":
		q = q.Order("hr.price_per_night DESC")
	default:
		q = q.Order("h.rating DESC, hr.price_per_night ASC")
	}

	offset := (f.Page - 1) * f.PageSize
	var items []dto.HotelSearchItem
	if err := q.Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	// Terapkan limit/offset pada query builder terstruktur
	q = q.Limit(f.PageSize).Offset(offset)
	items = nil
	if err := q.Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}