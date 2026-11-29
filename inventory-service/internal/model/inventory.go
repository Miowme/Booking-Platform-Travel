package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Seat struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FlightID    uuid.UUID `gorm:"type:uuid;index;not null" json:"flight_id"`
	SeatNumber  string    `gorm:"type:varchar(15);not null" json:"seat_number"`
	CabinClass  string    `gorm:"type:varchar(30);not null" json:"cabin_class"`
	Price       float64   `gorm:"type:numeric(12,2);not null" json:"price"`
	IsAvailable bool      `gorm:"index;not null;default:true" json:"is_available"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *Seat) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

type Flight struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Airline        string    `gorm:"type:varchar(100);index;not null" json:"airline"`
	FlightNumber   string    `gorm:"type:varchar(20);not null" json:"flight_number"`
	Origin         string    `gorm:"type:varchar(10);index;not null" json:"origin"`
	Destination    string    `gorm:"type:varchar(10);index;not null" json:"destination"`
	DepartureDate  string    `gorm:"type:varchar(20);index;not null" json:"departure_date"` // YYYY-MM-DD
	ReturnDate     string    `gorm:"type:varchar(20);index" json:"return_date,omitempty"`
	DepartureTime  time.Time `json:"departure_time"`
	ArrivalTime    time.Time `json:"arrival_time"`
	CabinClass     string    `gorm:"type:varchar(30);index;not null" json:"cabin_class"` // ECONOMY, BUSINESS, FIRST
	Price          float64   `gorm:"type:numeric(12,2);index;not null" json:"price"`
	Rating         float64   `gorm:"type:numeric(2,1);index;not null;default:4.0" json:"rating"`
	AvailableSeats int       `gorm:"index;not null" json:"available_seats"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (f *Flight) BeforeCreate(tx *gorm.DB) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	return nil
}

type Hotel struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string      `gorm:"type:varchar(150);not null" json:"name"`
	City      string      `gorm:"type:varchar(100);index;not null" json:"city"`
	HotelType string      `gorm:"type:varchar(50);index;not null" json:"hotel_type"` // HOTEL, RESORT, VILLA, APARTMENT
	Rating    float64     `gorm:"type:numeric(2,1);index;not null" json:"rating"`
	Address   string      `gorm:"type:varchar(255)" json:"address"`
	Rooms     []HotelRoom `gorm:"foreignKey:HotelID" json:"rooms,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

func (h *Hotel) BeforeCreate(tx *gorm.DB) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	return nil
}

type HotelRoom struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	HotelID        uuid.UUID `gorm:"type:uuid;index;not null" json:"hotel_id"`
	RoomName       string    `gorm:"type:varchar(120);not null" json:"room_name"`
	MaxGuests      int       `gorm:"not null" json:"max_guests"`
	PricePerNight  float64   `gorm:"type:numeric(12,2);index;not null" json:"price_per_night"`
	AvailableRooms int       `gorm:"index;not null" json:"available_rooms"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (r *HotelRoom) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}