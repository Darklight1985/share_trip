package repository

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"shareTrip/internal/model"
)

type RepoPg struct {
	pool *pgxpool.Pool
}

func NewRepoPg(pool *pgxpool.Pool) *RepoPg {
	return &RepoPg{pool: pool}
}

func (r *RepoPg) HealthCheck(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *RepoPg) GetPool() *pgxpool.Pool {
	return r.pool
}

func (r *RepoPg) Create(ctx context.Context, trip model.Trip) error {
	_, err := r.pool.Exec(
		ctx,
		`insert into trips (id, driver_id, from_point, to_point, seats) values ($1, $2, $3, $4, $5)`,
		trip.ID, trip.DriverId, trip.FromPoint, trip.ToPoint, trip.Seats,
	)
	if err != nil {
		return fmt.Errorf("error creating trip: %w", err)
	}
	return nil
}

func (r *RepoPg) FindByID(ctx context.Context, id string) (model.Trip, error) {
	var trip model.Trip
	err := r.pool.QueryRow(
		ctx,
		`select id, driver_id, from_point, to_point, departure_time, seats, status, created_at from trips where id=$1`,
		id,
	).Scan(&trip.ID, &trip.DriverId, &trip.FromPoint, &trip.ToPoint, &trip.DepartureTime, &trip.Seats, &trip.Status, &trip.CreatedAt)

	return trip, err
}
