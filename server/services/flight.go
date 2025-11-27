package services

import (
	"fmt"

	"aggregator/domain"
	"aggregator/repos"
)

type FlightService struct {
	repositories []repos.FlightRepository
}

// NewFlightService accepts one or more repositories and aggregates their results.
func NewFlightService(repositories ...repos.FlightRepository) *FlightService {
	return &FlightService{repositories: repositories}
}

func (s *FlightService) GetFlightsSorted(destination, sortBy string) ([]domain.Flight, error) {
	all := make([]domain.Flight, 0)

	for _, repo := range s.repositories {
		flights, err := repo.FetchFlights(destination)
		if err != nil {
			return nil, fmt.Errorf("repo error: %w", err)
		}
		all = append(all, flights...)
	}

	switch sortBy {
	case "price":
		domain.SortByPrice(all)
	case "time_travel":
		domain.SortByTravelTime(all)
	case "departure_date":
		domain.SortByDepartureTime(all)
	default:
		domain.SortByPrice(all)
	}

	return all, nil
}
