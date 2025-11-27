package config

import (
	"aggregator/controller"
	"aggregator/repos"
	"aggregator/services"
	"net/http"
)

func NewRouter(cfg Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", controller.Health)

	// wire two repositories (j-server1 and j-server2)
	repo1 := repos.NewJServerRepository(cfg.J1BaseURL)
	repo2 := repos.NewJServerRepository(cfg.J2BaseURL)

	flightSvc := services.NewFlightService(repo1, repo2)
	flightCtrl := controller.NewFlightsController(flightSvc)

	mux.HandleFunc("/flight", flightCtrl.Flight)
	return mux
}
