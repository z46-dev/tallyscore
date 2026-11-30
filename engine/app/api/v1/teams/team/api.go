package team

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/checks"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/groups"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects/attempts"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects/grade"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects/instructions"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects/submissions"
)

// Init registers team detail, group, and check routes.
func Init(router fiber.Router) {
	router.Get("/:teamID", Get)
	groups.Init(router)
	checks.Init(router)
	injects.Init(router)
	attempts.Init(router)
	submissions.Init(router)
	grade.Init(router)
	instructions.Init(router)
}
