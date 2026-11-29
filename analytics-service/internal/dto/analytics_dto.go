package dto

import "github.com/google/uuid"

type TimeSeriesPoint struct {
	Period       string  `json:"period"`
	BookingCount int64   `json:"booking_count"`
	Revenue      float64 `json:"revenue"`
}

type BookingAnalyticsResponse struct {
	TotalBookings      int64             `json:"total_bookings"`
	SuccessfulBookings int64             `json:"successful_bookings"`
	CancelledBookings  int64             `json:"cancelled_bookings"`
	FailedBookings     int64             `json:"failed_bookings"`
	ConversionRate     float64           `json:"conversion_rate_percent"`
	BookingsPerDay     []TimeSeriesPoint `json:"bookings_per_day"`
	BookingsPerMonth   []TimeSeriesPoint `json:"bookings_per_month"`
}

type RevenueAnalyticsResponse struct {
	TotalRevenue    float64           `json:"total_revenue"`
	RevenuePerDay   []TimeSeriesPoint `json:"revenue_per_day"`
	RevenuePerMonth []TimeSeriesPoint `json:"revenue_per_month"`
}

type PopularInventoryItem struct {
	InventoryID  uuid.UUID `json:"inventory_id"`
	BookingType  string    `json:"booking_type"`
	BookingCount int64     `json:"booking_count"`
	TotalRevenue float64   `json:"total_revenue"`
}

type PopularAnalyticsResponse struct {
	MostBookedFlight *PopularInventoryItem `json:"most_booked_flight,omitempty"`
	MostBookedHotel  *PopularInventoryItem `json:"most_booked_hotel,omitempty"`
	TopFlights       []PopularInventoryItem  `json:"top_flights"`
	TopHotels        []PopularInventoryItem  `json:"top_hotels"`
}