package dto

import "github.com/google/uuid"

type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

type FlightSearchFilter struct {
	Origin         string   `form:"origin"`
	Destination    string   `form:"destination"`
	DepartureDate  string   `form:"departure_date"`
	ReturnDate     string   `form:"return_date"`
	PassengerCount int      `form:"passenger_count"`
	CabinClass     string   `form:"cabin_class"`
	Airline        string   `form:"airline"`
	MinPrice       *float64 `form:"min_price"`
	MaxPrice       *float64 `form:"max_price"`
	MinRating      *float64 `form:"min_rating"`
	OnlyAvailable  bool     `form:"only_available"`
	SortBy         string   `form:"sort_by"` // price_asc, price_desc, rating_desc, departure_asc
	Page           int      `form:"page"`
	PageSize       int      `form:"page_size"`
}

type HotelSearchFilter struct {
	City          string   `form:"city"`
	CheckIn       string   `form:"check_in"`
	CheckOut      string   `form:"check_out"`
	GuestCount    int      `form:"guest_count"`
	RoomCount     int      `form:"room_count"`
	HotelType     string   `form:"hotel_type"`
	MinPrice      *float64 `form:"min_price"`
	MaxPrice      *float64 `form:"max_price"`
	MinRating     *float64 `form:"min_rating"`
	OnlyAvailable bool     `form:"only_available"`
	SortBy        string   `form:"sort_by"` // price_asc, price_desc, rating_desc
	Page          int      `form:"page"`
	PageSize      int      `form:"page_size"`
}

type HotelSearchItem struct {
	HotelID        uuid.UUID `json:"hotel_id"`
	HotelName      string    `json:"hotel_name"`
	City           string    `json:"city"`
	HotelType      string    `json:"hotel_type"`
	Rating         float64   `json:"rating"`
	Address        string    `json:"address"`
	RoomID         uuid.UUID `json:"room_id"`
	RoomName       string    `json:"room_name"`
	MaxGuests      int       `json:"max_guests"`
	PricePerNight  float64   `json:"price_per_night"`
	AvailableRooms int       `json:"available_rooms"`
}

type SearchResponse[T any] struct {
	Items      []T            `json:"items"`
	Pagination PaginationMeta `json:"pagination"`
	CacheHit   bool           `json:"cache_hit"`
}