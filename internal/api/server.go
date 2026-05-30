package api

import (
	"shareTrip/internal/repository"
	"shareTrip/internal/service"
)

type Server struct {
	TripService *service.TripService
}

func NewServer(repo *repository.RepoPg) *Server {
	return &Server{
		TripService: service.NewTripService(repo),
	}
}
