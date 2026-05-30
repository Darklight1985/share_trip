package domain

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shareTrip/internal/model"
	"shareTrip/internal/repository"
	"time"
)

type Trip struct {
	ID            string    `json:"id"`
	DriverId      string    `json:"driver_id"`
	FromPoint     string    `json:"from_point"`
	ToPoint       string    `json:"to_point"`
	DepartureTime time.Time `json:"departure_time"`
	Seats         int       `json:"seats"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type TripDomain struct {
	repo *repository.RepoPg
}

func NewTripDomain(repo *repository.RepoPg) *TripDomain {
	return &TripDomain{
		repo: repo,
	}
}

func (r *TripDomain) GetPool() *pgxpool.Pool {
	return r.repo.GetPool()
}

func (t Trip) String() string {
	return fmt.Sprintf("Trip{ID: %s, Driver: %s, From: %s, To: %s, Departure: %s, Seats: %d, Status: %s, CreatedAt: %s}",
		t.ID, t.DriverId, t.FromPoint, t.ToPoint,
		t.DepartureTime.Format(time.RFC3339), t.Seats, t.Status,
		t.CreatedAt.Format(time.RFC3339))
}

func (s *TripDomain) CreateTrip(ctx context.Context, req model.CreateTripReq) error {
	trip := model.Trip{
		ID:        uuid.New().String(),
		DriverId:  req.DriverId,
		FromPoint: req.FromPoint,
		ToPoint:   req.ToPoint,
		Seats:     req.Seats,
		Status:    "active",
	}
	return s.repo.Create(ctx, trip)
}
