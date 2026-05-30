package service

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"shareTrip/internal/domain"
	"shareTrip/internal/model"
	"shareTrip/internal/repository"
)

type TripService struct {
	domain *domain.TripDomain
}

func NewTripService(domain *domain.TripDomain) *TripService {
	return &TripService{
		domain: domain,
	}
}

func (r *TripService) GetPool() *pgxpool.Pool {
	return r.domain.GetPool()
}

func (s *TripService) CreateTrip(ctx context.Context, req model.CreateTripReq) error {
	_, err := repository.Tx[any](ctx, s.GetPool(), func(tx pgx.Tx) (*any, error) {
		err := s.CreateTrip(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("domain.CreateTrip: %w", err)
		}
		return nil, nil
	})

	if err != nil {
		return fmt.Errorf("failed in transaction: %w", err)
	}
	return nil
}

func (s *TripService) GetTrip(ctx context.Context, id string) (domain.Trip, error) {
	return s.FindByID(ctx, id)
}
