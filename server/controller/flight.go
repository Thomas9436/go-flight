package controller

import (
	"aggregator/services"
	"encoding/json"
	"net/http"
)

type FlightsController struct {
	service *services.FlightService
}

func NewFlightsController(service *services.FlightService) *FlightsController {
	return &FlightsController{service: service}
}

func (c *FlightsController) Flight(w http.ResponseWriter, r *http.Request) {
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "price"
	}

	dest := r.URL.Query().Get("dest")

	flights, err := c.service.GetFlightsSorted(dest, sortBy)
	if err != nil {
		http.Error(w, "upstream fetch failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(flights)
}
