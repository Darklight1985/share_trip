package api

import "github.com/gofiber/fiber/v2"

func (s *Server) Route(route fiber.Router) {
	route.Get("/ready/", s.Ready)
	route.Post("/trip/create", s.CreateTrip)
	route.Get("/trip/:id", s.GetTrip)
}
