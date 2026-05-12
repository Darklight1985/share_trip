package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"shareTrip/internal/domain"
)

type CreateTripReq struct {
	Id        string `json:"id"`
	DriverId  string `json:"driver_id"`
	FromPoint string `json:"from_point"`
	ToPoint   string `json:"to_point"`
	Seats     int    `json:"seats"`
}

func (s *Server) CreateTrip(c *fiber.Ctx) error {
	var req CreateTripReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	if req.DriverId == "" || req.FromPoint == "" || req.ToPoint == "" {
		return fiber.NewError(fiber.StatusBadRequest, "invalid params")
	}

	err := s.Repository.Create(c.Context(), domain.Trip{
		ID:        uuid.New().String(),
		DriverId:  req.DriverId,
		FromPoint: req.FromPoint,
		ToPoint:   req.ToPoint,
		Seats:     req.Seats,
	})
	if err != nil {
		log.Errorw("create trip", "error", err)
		return fiber.NewError(fiber.StatusInternalServerError, "database down")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{})
}
