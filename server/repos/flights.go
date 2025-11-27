package repos

import (
	"aggregator/domain"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// HTTPFlightRepo assumes the upstream returns the same JSON shape as our domain.Flight
// This is a permissive repo to talk to upstreams that already conform to our domain.
type HTTPFlightRepo struct {
	BaseURL string
	Client  *http.Client
}

func NewHTTPFlightRepo(baseURL string) *HTTPFlightRepo {
	return &HTTPFlightRepo{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (r *HTTPFlightRepo) FetchFlights(destination string) ([]domain.Flight, error) {
	url := fmt.Sprintf("%s/flights", r.BaseURL)
	if destination != "" {
		url = url + "?to=" + destination
	}
	resp, err := r.Client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch upstream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream error: %s", resp.Status)
	}

	var flights []domain.Flight
	if err := json.NewDecoder(resp.Body).Decode(&flights); err != nil {
		return nil, fmt.Errorf("decode upstream: %w", err)
	}

	for i := range flights {
		if flights[i].TravelMinutes == 0 && !flights[i].DepartureTime.IsZero() && !flights[i].ArrivalTime.IsZero() {
			flights[i].TravelMinutes = int(flights[i].ArrivalTime.Sub(flights[i].DepartureTime).Minutes())
		}
	}

	return flights, nil
}
