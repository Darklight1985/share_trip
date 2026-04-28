package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

func (s *Server) Ready(c *fiber.Ctx) error {

	err := s.Repository.HealthCheck(c.Context())
	if err != nil {
		log.Errorw("health check", "error", err)
		return fiber.NewError(fiber.StatusInternalServerError, "database down")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{})
}
