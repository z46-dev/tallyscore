package groups

import "github.com/gofiber/fiber/v3"

// Init registers the group template endpoint.
func Init(router fiber.Router) {
	router.Get("/groups", List)
}
