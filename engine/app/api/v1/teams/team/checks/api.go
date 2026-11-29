package checks

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/checks/history"
)

// Init registers the instantiated checks for one team.
func Init(router fiber.Router) {
	router.Get("/:teamID/checks", List)
	history.Init(router)
}
