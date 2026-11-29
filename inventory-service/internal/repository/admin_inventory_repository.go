package repository

import (
	"booking-platform/inventory-service/internal/model"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInventoryNotFound = errors.New("inventory item not found")

type AdminInventoryRepository interface {
	CreateFlight(ctx context.Context, f *model.Flight) error
	GetFlight(ctx context.Context, id uuid.UUID) (*model.Flight, error)
	ListFlights(ctx context.Context) ([]model.Flight, error)
	UpdateFlight(ctx context.Context, f *model.Flight) error
	DeleteFlight(ctx context.Context, id uuid.UUID) error

	CreateHotel(ctx context.Context, h *model.Hotel) error
	GetHotel(ctx context.Context, id uuid.UUID) (*model.Hotel, error)
	ListHotels(ctx context.Context) ([]model.Hotel, error)
	UpdateHotel(ctx context.Context, h *model.Hotel) error
	DeleteHotel(ctx context.Context, id uuid.UUID) error

	CreateRoom(ctx context.Context, r *model.HotelRoom) error
	GetRoom(ctx context.Context, id uuid.UUID) (*model.HotelRoom, error)
	ListRooms(ctx context.Context) ([]model.HotelRoom, error)
	UpdateRoom(ctx context.Context, r *model.HotelRoom) error
	DeleteRoom(ctx context.Context, id uuid.UUID) error

	CreateSeat(ctx context.Context, s *model.Seat) error
	GetSeat(ctx context.Context, id uuid.UUID) (*model.Seat, error)
	ListSeats(ctx context.Context) ([]model.Seat, error)
	UpdateSeat(ctx context.Context, s *model.Seat) error
	DeleteSeat(ctx context.Context, id uuid.UUID) error
}

type adminInventoryRepository struct {
	db *gorm.DB
}

func NewAdminInventoryRepository(db *gorm.DB) AdminInventoryRepository {
	return &adminInventoryRepository{db: db}
}

func (r *adminInventoryRepository) CreateFlight(ctx context.Context, f *model.Flight) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *adminInventoryRepository) GetFlight(ctx context.Context, id uuid.UUID) (*model.Flight, error) {
	var f model.Flight
	if err := r.db.WithContext(ctx).First(&f, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInventoryNotFound
		}
		return nil, err
	}
	return &f, nil
}

func (r *adminInventoryRepository) ListFlights(ctx context.Context) ([]model.Flight, error) {
	var list []model.Flight
	err := r.db.WithContext(ctx).Order("departure_time ASC").Find(&list).Error
	return list, err
}

func (r *adminInventoryRepository) UpdateFlight(ctx context.Context, f *model.Flight) error {
	return r.db.WithContext(ctx).Save(f).Error
}

func (r *adminInventoryRepository) DeleteFlight(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&model.Flight{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInventoryNotFound
	}
	return nil
}

func (r *adminInventoryRepository) CreateHotel(ctx context.Context, h *model.Hotel) error {
	return r.db.WithContext(ctx).Create(h).Error
}

func (r *adminInventoryRepository) GetHotel(ctx context.Context, id uuid.UUID) (*model.Hotel, error) {
	var h model.Hotel
	if err := r.db.WithContext(ctx).Preload("Rooms").First(&h, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInventoryNotFound
		}
		return nil, err
	}
	return &h, nil
}

func (r *adminInventoryRepository) ListHotels(ctx context.Context) ([]model.Hotel, error) {
	var list []model.Hotel
	err := r.db.WithContext(ctx).Preload("Rooms").Order("name ASC").Find(&list).Error
	return list, err
}

func (r *adminInventoryRepository) UpdateHotel(ctx context.Context, h *model.Hotel) error {
	return r.db.WithContext(ctx).Save(h).Error
}

func (r *adminInventoryRepository) DeleteHotel(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&model.Hotel{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInventoryNotFound
	}
	return nil
}

func (r *adminInventoryRepository) CreateRoom(ctx context.Context, rm *model.HotelRoom) error {
	return r.db.WithContext(ctx).Create(rm).Error
}

func (r *adminInventoryRepository) GetRoom(ctx context.Context, id uuid.UUID) (*model.HotelRoom, error) {
	var rm model.HotelRoom
	if err := r.db.WithContext(ctx).First(&rm, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInventoryNotFound
		}
		return nil, err
	}
	return &rm, nil
}

func (r *adminInventoryRepository) ListRooms(ctx context.Context) ([]model.HotelRoom, error) {
	var list []model.HotelRoom
	err := r.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *adminInventoryRepository) UpdateRoom(ctx context.Context, rm *model.HotelRoom) error {
	return r.db.WithContext(ctx).Save(rm).Error
}

func (r *adminInventoryRepository) DeleteRoom(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&model.HotelRoom{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInventoryNotFound
	}
	return nil
}

func (r *adminInventoryRepository) CreateSeat(ctx context.Context, s *model.Seat) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *adminInventoryRepository) GetSeat(ctx context.Context, id uuid.UUID) (*model.Seat, error) {
	var s model.Seat
	if err := r.db.WithContext(ctx).First(&s, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInventoryNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *adminInventoryRepository) ListSeats(ctx context.Context) ([]model.Seat, error) {
	var list []model.Seat
	err := r.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (r *adminInventoryRepository) UpdateSeat(ctx context.Context, s *model.Seat) error {
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *adminInventoryRepository) DeleteSeat(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&model.Seat{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInventoryNotFound
	}
	return nil
}