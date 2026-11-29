package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateFlightRequest struct {
	Airline        string    `json:"airline" binding:"required"`
	FlightNumber   string    `json:"flight_number" binding:"required"`
	Origin         string    `json:"origin" binding:"required,min=3,max=10"`
	Destination    string    `json:"destination" binding:"required,min=3,max=10"`
	DepartureDate  string    `json:"departure_date" binding:"required"`
	ReturnDate     string    `json:"return_date"`
	DepartureTime  time.Time `json:"departure_time" binding:"required"`
	ArrivalTime    time.Time `json:"arrival_time" binding:"required"`
	CabinClass     string    `json:"cabin_class" binding:"required"`
	Price          float64   `json:"price" binding:"required,gt=0"`
	Rating         float64   `json:"rating"`
	AvailableSeats int       `json:"available_seats" binding:"required,min=0"`
}

type UpdateFlightRequest struct {
	Airline        *string    `json:"airline"`
	FlightNumber   *string    `json:"flight_number"`
	Origin         *string    `json:"origin"`
	Destination    *string    `json:"destination"`
	DepartureDate  *string    `json:"departure_date"`
	ReturnDate     *string    `json:"return_date"`
	DepartureTime  *time.Time `json:"departure_time"`
	ArrivalTime    *time.Time `json:"arrival_time"`
	CabinClass     *string    `json:"cabin_class"`
	Rating         *float64   `json:"rating"`
	Price          *float64   `json:"price"`
	AvailableSeats *int       `json:"available_seats"`
}

type CreateHotelRequest struct {
	Name      string  `json:"name" binding:"required"`
	City      string  `json:"city" binding:"required"`
	HotelType string  `json:"hotel_type" binding:"required"`
	Rating    float64 `json:"rating" binding:"required,min=0,max=5"`
	Address   string  `json:"address"`
}

type UpdateHotelRequest struct {
	Name      *string  `json:"name"`
	City      *string  `json:"city"`
	HotelType *string  `json:"hotel_type"`
	Rating    *float64 `json:"rating"`
	Address   *string  `json:"address"`
}

type CreateRoomRequest struct {
	HotelID        uuid.UUID `json:"hotel_id" binding:"required"`
	RoomName       string    `json:"room_name" binding:"required"`
	MaxGuests      int       `json:"max_guests" binding:"required,min=1"`
	PricePerNight  float64   `json:"price_per_night" binding:"required,gt=0"`
	AvailableRooms int       `json:"available_rooms" binding:"required,min=0"`
}

type UpdateRoomRequest struct {
	RoomName       *string  `json:"room_name"`
	MaxGuests      *int     `json:"max_guests"`
	PricePerNight  *float64 `json:"price_per_night"`
	AvailableRooms *int     `json:"available_rooms"`
}

type CreateSeatRequest struct {
	FlightID    uuid.UUID `json:"flight_id" binding:"required"`
	SeatNumber  string    `json:"seat_number" binding:"required"`
	CabinClass  string    `json:"cabin_class" binding:"required"`
	Price       float64   `json:"price" binding:"required,gt=0"`
	IsAvailable *bool     `json:"is_available"`
}

type UpdateSeatRequest struct {
	SeatNumber  *string  `json:"seat_number"`
	CabinClass  *string  `json:"cabin_class"`
	Price       *float64 `json:"price"`
	IsAvailable *bool    `json:"is_available"`
}

type UpdatePriceRequest struct {
	Price float64 `json:"price" binding:"required,gt=0"`
}

type UpdateAvailabilityRequest struct {
	Quantity    *int  `json:"quantity"`
	IsAvailable *bool `json:"is_available"`
}