package checks

import "github.com/gofiber/fiber/v3"

// Init registers the check template endpoint.
func Init(router fiber.Router) {
	router.Get("/checks", List)
}
