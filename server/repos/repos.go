package repos

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"aggregator/domain"
)

type FlightRepository interface {
	FetchFlights(destination string) ([]domain.Flight, error)
}

// jServerFlightResponse models the JSON shape returned by j-servers.
type jServerFlightResponse struct {
	ID          string  `json:"id"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	Price       float64 `json:"price"`
	DepartureAt string  `json:"departure_at"` // ex: "2025-01-02T15:04:05Z"
	ArrivalAt   string  `json:"arrival_at"`
}

type JServerRepository struct {
	baseURL string
	client  *http.Client
}

func NewJServerRepository(baseURL string) *JServerRepository {
	return &JServerRepository{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (r *JServerRepository) FetchFlights(destination string) ([]domain.Flight, error) {
	// try both endpoints; ignore context
	tryPaths := []string{"/flights", "/flight_to_book"}
	var lastErr error
	for _, p := range tryPaths {
		url := r.baseURL + p
		if destination != "" {
			url = url + "?to=" + destination
		}

		resp, err := r.client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("j-server error: %s", resp.Status)
			continue
		}

		if p == "/flights" {
			var jf []struct {
				ID               string  `json:"id"`
				BookingID        string  `json:"bookingId"`
				Status           string  `json:"status"`
				DepartureAirport string  `json:"departureAirport"`
				ArrivalAirport   string  `json:"arrivalAirport"`
				DepartureTime    string  `json:"departureTime"`
				ArrivalTime      string  `json:"arrivalTime"`
				Price            float64 `json:"price"`
				Currency         string  `json:"currency"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&jf); err != nil {
				lastErr = err
				continue
			}
			flights := make([]domain.Flight, 0, len(jf))
			for _, rF := range jf {
				dep, _ := time.Parse(time.RFC3339, rF.DepartureTime)
				arr, _ := time.Parse(time.RFC3339, rF.ArrivalTime)
				travelMinutes := 0
				if !dep.IsZero() && !arr.IsZero() {
					travelMinutes = int(arr.Sub(dep).Minutes())
				}
				flights = append(flights, domain.Flight{
					ID:            rF.ID,
					BookingID:     rF.BookingID,
					Status:        rF.Status,
					Origin:        rF.DepartureAirport,
					Destination:   rF.ArrivalAirport,
					Price:         rF.Price,
					Currency:      rF.Currency,
					DepartureTime: dep,
					ArrivalTime:   arr,
					TravelMinutes: travelMinutes,
				})
			}
			return flights, nil
		}

		if p == "/flight_to_book" {
			var jf2 []struct {
				Reference string `json:"reference"`
				Status    string `json:"status"`
				Traveler  struct {
					FirstName string `json:"firstName"`
					LastName  string `json:"lastName"`
				} `json:"traveler"`
				Segments []struct {
					Flight struct {
						Number string `json:"number"`
						From   string `json:"from"`
						To     string `json:"to"`
						Depart string `json:"depart"`
						Arrive string `json:"arrive"`
					} `json:"flight"`
				} `json:"segments"`
				Total struct {
					Amount   float64 `json:"amount"`
					Currency string  `json:"currency"`
				} `json:"total"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&jf2); err != nil {
				lastErr = err
				continue
			}
			flights := make([]domain.Flight, 0, len(jf2))
			for _, rF := range jf2 {
				if len(rF.Segments) == 0 {
					continue
				}
				first := rF.Segments[0].Flight
				last := rF.Segments[len(rF.Segments)-1].Flight
				dep, _ := time.Parse(time.RFC3339, first.Depart)
				arr, _ := time.Parse(time.RFC3339, last.Arrive)
				travelMinutes := 0
				if !dep.IsZero() && !arr.IsZero() {
					travelMinutes = int(arr.Sub(dep).Minutes())
				}
				flights = append(flights, domain.Flight{
					ID:            rF.Reference,
					BookingID:     rF.Reference,
					Status:        rF.Status,
					Origin:        first.From,
					Destination:   last.To,
					Price:         rF.Total.Amount,
					Currency:      rF.Total.Currency,
					DepartureTime: dep,
					ArrivalTime:   arr,
					TravelMinutes: travelMinutes,
				})
			}
			return flights, nil
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("no usable endpoint found on j-server")
}
