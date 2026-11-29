package service

import (
	"booking-platform/inventory-service/internal/dto"
	"booking-platform/inventory-service/internal/model"
	"booking-platform/inventory-service/internal/repository"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidAvailabilityPayload = errors.New("invalid availability payload for inventory type")

type AdminInventoryService interface {
	CreateFlight(ctx context.Context, req dto.CreateFlightRequest) (*model.Flight, error)
	GetFlight(ctx context.Context, id uuid.UUID) (*model.Flight, error)
	ListFlights(ctx context.Context) ([]model.Flight, error)
	UpdateFlight(ctx context.Context, id uuid.UUID, req dto.UpdateFlightRequest) (*model.Flight, error)
	DeleteFlight(ctx context.Context, id uuid.UUID) error

	CreateHotel(ctx context.Context, req dto.CreateHotelRequest) (*model.Hotel, error)
	GetHotel(ctx context.Context, id uuid.UUID) (*model.Hotel, error)
	ListHotels(ctx context.Context) ([]model.Hotel, error)
	UpdateHotel(ctx context.Context, id uuid.UUID, req dto.UpdateHotelRequest) (*model.Hotel, error)
	DeleteHotel(ctx context.Context, id uuid.UUID) error

	CreateRoom(ctx context.Context, req dto.CreateRoomRequest) (*model.HotelRoom, error)
	GetRoom(ctx context.Context, id uuid.UUID) (*model.HotelRoom, error)
	ListRooms(ctx context.Context) ([]model.HotelRoom, error)
	UpdateRoom(ctx context.Context, id uuid.UUID, req dto.UpdateRoomRequest) (*model.HotelRoom, error)
	DeleteRoom(ctx context.Context, id uuid.UUID) error

	CreateSeat(ctx context.Context, req dto.CreateSeatRequest) (*model.Seat, error)
	GetSeat(ctx context.Context, id uuid.UUID) (*model.Seat, error)
	ListSeats(ctx context.Context) ([]model.Seat, error)
	UpdateSeat(ctx context.Context, id uuid.UUID, req dto.UpdateSeatRequest) (*model.Seat, error)
	DeleteSeat(ctx context.Context, id uuid.UUID) error

	UpdatePrice(ctx context.Context, invType string, id uuid.UUID, price float64) (any, error)
	UpdateAvailability(ctx context.Context, invType string, id uuid.UUID, req dto.UpdateAvailabilityRequest) (any, error)
}

type adminInventoryService struct {
	repo repository.AdminInventoryRepository
}

func NewAdminInventoryService(repo repository.AdminInventoryRepository) AdminInventoryService {
	return &adminInventoryService{repo: repo}
}

func (s *adminInventoryService) CreateFlight(ctx context.Context, req dto.CreateFlightRequest) (*model.Flight, error) {
	rating := req.Rating
	if rating == 0 {
		rating = 4.0
	}
	f := &model.Flight{
		Airline:        req.Airline,
		FlightNumber:   req.FlightNumber,
		Origin:         strings.ToUpper(req.Origin),
		Destination:    strings.ToUpper(req.Destination),
		DepartureDate:  req.DepartureDate,
		ReturnDate:     req.ReturnDate,
		DepartureTime:  req.DepartureTime,
		ArrivalTime:    req.ArrivalTime,
		CabinClass:     strings.ToUpper(req.CabinClass),
		Price:          req.Price,
		Rating:         rating,
		AvailableSeats: req.AvailableSeats,
	}
	if err := s.repo.CreateFlight(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *adminInventoryService) GetFlight(ctx context.Context, id uuid.UUID) (*model.Flight, error) {
	return s.repo.GetFlight(ctx, id)
}

func (s *adminInventoryService) ListFlights(ctx context.Context) ([]model.Flight, error) {
	return s.repo.ListFlights(ctx)
}

func (s *adminInventoryService) UpdateFlight(ctx context.Context, id uuid.UUID, req dto.UpdateFlightRequest) (*model.Flight, error) {
	f, err := s.repo.GetFlight(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Airline != nil {
		f.Airline = *req.Airline
	}
	if req.FlightNumber != nil {
		f.FlightNumber = *req.FlightNumber
	}
	if req.Origin != nil {
		f.Origin = strings.ToUpper(*req.Origin)
	}
	if req.Destination != nil {
		f.Destination = strings.ToUpper(*req.Destination)
	}
	if req.DepartureDate != nil {
		f.DepartureDate = *req.DepartureDate
	}
	if req.ReturnDate != nil {
		f.ReturnDate = *req.ReturnDate
	}
	if req.DepartureTime != nil {
		f.DepartureTime = *req.DepartureTime
	}
	if req.ArrivalTime != nil {
		f.ArrivalTime = *req.ArrivalTime
	}
	if req.CabinClass != nil {
		f.CabinClass = strings.ToUpper(*req.CabinClass)
	}
	if req.Rating != nil {
		f.Rating = *req.Rating
	}
	if req.Price != nil {
		f.Price = *req.Price
	}
	if req.AvailableSeats != nil {
		f.AvailableSeats = *req.AvailableSeats
	}
	if err := s.repo.UpdateFlight(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *adminInventoryService) DeleteFlight(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteFlight(ctx, id)
}

func (s *adminInventoryService) CreateHotel(ctx context.Context, req dto.CreateHotelRequest) (*model.Hotel, error) {
	h := &model.Hotel{
		Name:      req.Name,
		City:      req.City,
		HotelType: strings.ToUpper(req.HotelType),
		Rating:    req.Rating,
		Address:   req.Address,
	}
	if err := s.repo.CreateHotel(ctx, h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *adminInventoryService) GetHotel(ctx context.Context, id uuid.UUID) (*model.Hotel, error) {
	return s.repo.GetHotel(ctx, id)
}

func (s *adminInventoryService) ListHotels(ctx context.Context) ([]model.Hotel, error) {
	return s.repo.ListHotels(ctx)
}

func (s *adminInventoryService) UpdateHotel(ctx context.Context, id uuid.UUID, req dto.UpdateHotelRequest) (*model.Hotel, error) {
	h, err := s.repo.GetHotel(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		h.Name = *req.Name
	}
	if req.City != nil {
		h.City = *req.City
	}
	if req.HotelType != nil {
		h.HotelType = strings.ToUpper(*req.HotelType)
	}
	if req.Rating != nil {
		h.Rating = *req.Rating
	}
	if req.Address != nil {
		h.Address = *req.Address
	}
	if err := s.repo.UpdateHotel(ctx, h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *adminInventoryService) DeleteHotel(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteHotel(ctx, id)
}

func (s *adminInventoryService) CreateRoom(ctx context.Context, req dto.CreateRoomRequest) (*model.HotelRoom, error) {
	rm := &model.HotelRoom{
		HotelID:        req.HotelID,
		RoomName:       req.RoomName,
		MaxGuests:      req.MaxGuests,
		PricePerNight:  req.PricePerNight,
		AvailableRooms: req.AvailableRooms,
	}
	if err := s.repo.CreateRoom(ctx, rm); err != nil {
		return nil, err
	}
	return rm, nil
}

func (s *adminInventoryService) GetRoom(ctx context.Context, id uuid.UUID) (*model.HotelRoom, error) {
	return s.repo.GetRoom(ctx, id)
}

func (s *adminInventoryService) ListRooms(ctx context.Context) ([]model.HotelRoom, error) {
	return s.repo.ListRooms(ctx)
}

func (s *adminInventoryService) UpdateRoom(ctx context.Context, id uuid.UUID, req dto.UpdateRoomRequest) (*model.HotelRoom, error) {
	rm, err := s.repo.GetRoom(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.RoomName != nil {
		rm.RoomName = *req.RoomName
	}
	if req.MaxGuests != nil {
		rm.MaxGuests = *req.MaxGuests
	}
	if req.PricePerNight != nil {
		rm.PricePerNight = *req.PricePerNight
	}
	if req.AvailableRooms != nil {
		rm.AvailableRooms = *req.AvailableRooms
	}
	if err := s.repo.UpdateRoom(ctx, rm); err != nil {
		return nil, err
	}
	return rm, nil
}

func (s *adminInventoryService) DeleteRoom(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteRoom(ctx, id)
}

func (s *adminInventoryService) CreateSeat(ctx context.Context, req dto.CreateSeatRequest) (*model.Seat, error) {
	avail := true
	if req.IsAvailable != nil {
		avail = *req.IsAvailable
	}
	seat := &model.Seat{
		FlightID:    req.FlightID,
		SeatNumber:  strings.ToUpper(req.SeatNumber),
		CabinClass:  strings.ToUpper(req.CabinClass),
		Price:       req.Price,
		IsAvailable: avail,
	}
	if err := s.repo.CreateSeat(ctx, seat); err != nil {
		return nil, err
	}
	return seat, nil
}

func (s *adminInventoryService) GetSeat(ctx context.Context, id uuid.UUID) (*model.Seat, error) {
	return s.repo.GetSeat(ctx, id)
}

func (s *adminInventoryService) ListSeats(ctx context.Context) ([]model.Seat, error) {
	return s.repo.ListSeats(ctx)
}

func (s *adminInventoryService) UpdateSeat(ctx context.Context, id uuid.UUID, req dto.UpdateSeatRequest) (*model.Seat, error) {
	seat, err := s.repo.GetSeat(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.SeatNumber != nil {
		seat.SeatNumber = strings.ToUpper(*req.SeatNumber)
	}
	if req.CabinClass != nil {
		seat.CabinClass = strings.ToUpper(*req.CabinClass)
	}
	if req.Price != nil {
		seat.Price = *req.Price
	}
	if req.IsAvailable != nil {
		seat.IsAvailable = *req.IsAvailable
	}
	if err := s.repo.UpdateSeat(ctx, seat); err != nil {
		return nil, err
	}
	return seat, nil
}

func (s *adminInventoryService) DeleteSeat(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteSeat(ctx, id)
}

func (s *adminInventoryService) UpdatePrice(ctx context.Context, invType string, id uuid.UUID, price float64) (any, error) {
	switch strings.ToLower(invType) {
	case "flight":
		return s.UpdateFlight(ctx, id, dto.UpdateFlightRequest{Price: &price})
	case "room":
		return s.UpdateRoom(ctx, id, dto.UpdateRoomRequest{PricePerNight: &price})
	case "seat":
		return s.UpdateSeat(ctx, id, dto.UpdateSeatRequest{Price: &price})
	default:
		return nil, ErrInvalidAvailabilityPayload
	}
}

func (s *adminInventoryService) UpdateAvailability(ctx context.Context, invType string, id uuid.UUID, req dto.UpdateAvailabilityRequest) (any, error) {
	switch strings.ToLower(invType) {
	case "flight":
		if req.Quantity == nil {
			return nil, ErrInvalidAvailabilityPayload
		}
		return s.UpdateFlight(ctx, id, dto.UpdateFlightRequest{AvailableSeats: req.Quantity})
	case "room":
		if req.Quantity == nil {
			return nil, ErrInvalidAvailabilityPayload
		}
		return s.UpdateRoom(ctx, id, dto.UpdateRoomRequest{AvailableRooms: req.Quantity})
	case "seat":
		if req.IsAvailable == nil {
			return nil, ErrInvalidAvailabilityPayload
		}
		return s.UpdateSeat(ctx, id, dto.UpdateSeatRequest{IsAvailable: req.IsAvailable})
	default:
		return nil, ErrInvalidAvailabilityPayload
	}
}