package instructions

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Get serves the configured document for an assigned inject.
func Get(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		inject   *config.InjectConfig
		user     *db.User = auth.User(ctx)
	)

	if _, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	if inject, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	if !user.Grader && !teaminjects.Available(inject, time.Now()) {
		err = fiber.NewError(fiber.StatusConflict, "inject is not currently available")
		return
	}

	if inject.Instructions == nil || inject.Instructions.DocumentFile == "" {
		err = fiber.ErrNotFound
		return
	}

	err = teaminjects.SendLocalFile(ctx, inject.Instructions.DocumentFile)
	return
}
