package domain

import (
	"sort"
	"time"
)

// sort by price ascending
func SortByPrice(flights []Flight) {
	sort.Slice(flights, func(i, j int) bool {
		return flights[i].Price < flights[j].Price
	})
}

// sort by travel time in minutes
func SortByTravelTime(flights []Flight) {
	sort.Slice(flights, func(i, j int) bool {
		return flights[i].TravelMinutes < flights[j].TravelMinutes
	})
}

// sort by departure time ascending
func SortByDepartureTime(flights []Flight) {
	sort.Slice(flights, func(i, j int) bool {
		zi := flights[i].DepartureTime
		zj := flights[j].DepartureTime
		if zi.IsZero() && zj.IsZero() {
			return false
		}
		if zi.IsZero() {
			return false
		}
		if zj.IsZero() {
			return true
		}
		return zi.Before(zj)
	})
}

// Helper to parse RFC3339-ish times used by upstream servers.
func parseTimeOrZero(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
