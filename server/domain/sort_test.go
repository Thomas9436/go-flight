package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSorts(t *testing.T) {
	t0 := time.Date(2025, 1, 2, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2025, 1, 3, 9, 0, 0, 0, time.UTC)

	flights := []Flight{
		{ID: "a", Price: 300, TravelMinutes: 180, DepartureTime: t2},
		{ID: "b", Price: 100, TravelMinutes: 60, DepartureTime: t0},
		{ID: "c", Price: 200, TravelMinutes: 120, DepartureTime: t1},
	}

	// price
	s := append([]Flight(nil), flights...)
	SortByPrice(s)
	assert.Equal(t, "b", s[0].ID)
	assert.Equal(t, "c", s[1].ID)
	assert.Equal(t, "a", s[2].ID)

	// travel time
	s = append([]Flight(nil), flights...)
	SortByTravelTime(s)
	assert.Equal(t, "b", s[0].ID)
	assert.Equal(t, "c", s[1].ID)
	assert.Equal(t, "a", s[2].ID)

	// departure time
	s = append([]Flight(nil), flights...)
	SortByDepartureTime(s)
	assert.Equal(t, "b", s[0].ID)
	assert.Equal(t, "c", s[1].ID)
	assert.Equal(t, "a", s[2].ID)
}
