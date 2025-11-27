package services

import (
	"testing"
	"time"

	"aggregator/domain"

	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	flights []domain.Flight
}

func (m *mockRepo) FetchFlights(destination string) ([]domain.Flight, error) {
	return m.flights, nil
}

func TestFlightServiceSorting(t *testing.T) {
	t0 := time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC)

	f1 := domain.Flight{ID: "a", Price: 300, TravelMinutes: 180, DepartureTime: t1}
	f2 := domain.Flight{ID: "b", Price: 100, TravelMinutes: 60, DepartureTime: t0}

	repo1 := &mockRepo{flights: []domain.Flight{f1}}
	repo2 := &mockRepo{flights: []domain.Flight{f2}}

	svc := NewFlightService(repo1, repo2)

	got, err := svc.GetFlightsSorted("", "price")
	assert.NoError(t, err)
	assert.Equal(t, "b", got[0].ID)

	got2, err := svc.GetFlightsSorted("", "departure_date")
	assert.NoError(t, err)
	assert.Equal(t, "b", got2[0].ID)
}
