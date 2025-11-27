package domain

import "time"

// omitempty used to skip zero-value fields in JSON output
type Flight struct {
	ID            string    `json:"id"`
	BookingID     string    `json:"bookingId,omitempty"`
	Status        string    `json:"status,omitempty"`
	Origin        string    `json:"origin,omitempty"`
	Destination   string    `json:"destination,omitempty"`
	Price         float64   `json:"price"`
	Currency      string    `json:"currency,omitempty"`
	DepartureTime time.Time `json:"departure_time,omitempty"`
	ArrivalTime   time.Time `json:"arrival_time,omitempty"`
	TravelMinutes int       `json:"travel_minutes,omitempty"`
}
