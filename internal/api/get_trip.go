package api

import (
	"github.com/gofiber/fiber/v2"
	"shareTrip/internal/domain"
)

type GetTripResp struct {
	domain.Trip `json:"trip"`
}

func (server *Server) GetTrip(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid ID")
	}

	trip, err := server.Repository.FindByID(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Error getting trip")
	}

	return c.Status(fiber.StatusOK).JSON(GetTripResp{trip})
}
