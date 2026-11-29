package teams

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team"
)

// Init registers team collection and team-specific routes.
func Init(router fiber.Router) {
	router.Get("/teams", List)
	team.Init(router.Group("/teams"))
}
