package services

import (
	"aggregator/domain"
	"aggregator/repos"
	"context"
)

type FlightService struct {
	repo repos.FlightRepository
}

func NewFlightService(r repos.FlightRepository) *FlightService {
	return &FlightService{repo: r}
}

func (s *FlightService) List(ctx context.Context) ([]domain.Flight, error) {
	return s.repo.List(ctx)
}

