package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"shareTrip/internal/model"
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
	if req.DriverId == "" {
		return fiber.NewError(fiber.StatusBadRequest, "driver_id is required")
	}
	if req.FromPoint == "" {
		return fiber.NewError(fiber.StatusBadRequest, "from_point is required")
	}
	if req.ToPoint == "" {
		return fiber.NewError(fiber.StatusBadRequest, "to_point is required")
	}

	err := s.TripService.CreateTrip(c.Context(), model.CreateTripReq(req))
	if err != nil {
		log.Errorw("u.TripService.CreateTrip: %w", err)
		return fiber.NewError(fiber.StatusInternalServerError, "database down")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{})
}
