package api

import (
	"github.com/gofiber/fiber/v2"
	"shareTrip/internal/model"
)

type GetTripResp struct {
	Trip model.Trip `json:"trip"`
}

func (server *Server) GetTrip(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
	}

	trip, err := server.TripService.GetTrip(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Error getting trip")
	}

	return c.Status(fiber.StatusOK).JSON(GetTripResp{Trip: trip})
}
