package service

import (
	"context"
	"github.com/google/uuid"
	"shareTrip/internal/domain"
	"shareTrip/internal/repository"
)

type TripService struct {
	repo *repository.RepoPg
}

func NewTripService(repo *repository.RepoPg) *TripService {
	return &TripService{
		repo: repo,
	}
}

func (s *TripService) CreateTrip(ctx context.Context, driverID, fromPoint, toPoint string, seats int) error {
	trip := domain.Trip{
		ID:        uuid.New().String(),
		DriverId:  driverID,
		FromPoint: fromPoint,
		ToPoint:   toPoint,
		Seats:     seats,
		Status:    "active",
	}
	return s.repo.Create(ctx, trip)
}

func (s *TripService) GetTrip(ctx context.Context, id string) (domain.Trip, error) {
	return s.repo.FindByID(ctx, id)
}
