package history

import "github.com/gofiber/fiber/v3"

// Init registers the team check history route.
func Init(router fiber.Router) {
	router.Get("/:teamID/checks/history", List)
}
