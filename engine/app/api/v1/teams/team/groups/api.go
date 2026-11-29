package groups

import "github.com/gofiber/fiber/v3"

// Init registers the groups selected by one team.
func Init(router fiber.Router) {
	router.Get("/:teamID/groups", List)
}
