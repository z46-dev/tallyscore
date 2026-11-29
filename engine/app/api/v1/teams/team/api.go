package team

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/checks"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/groups"
)

// Init registers team detail, group, and check routes.
func Init(router fiber.Router) {
	router.Get("/:teamID", Get)
	groups.Init(router)
	checks.Init(router)
}
