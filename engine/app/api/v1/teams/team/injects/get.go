package injects

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Get returns one assigned inject without answer keys.
func Get(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
	)

	var user *db.User
	if user, err = AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	var inject = (*config.InjectConfig)(nil)
	if inject, err = AssignedInject(teamID, injectID); err != nil {
		return
	}

	if !user.Grader && !Available(inject, time.Now()) {
		err = fiber.NewError(fiber.StatusConflict, "inject is not currently available")
		return
	}

	if !user.Grader && inject.Quiz != nil && inject.Quiz.TimeLimitSeconds > 0 {
		if _, err = db.StartInject(teamID, injectID); err != nil {
			return fiber.ErrInternalServerError
		}
	}

	var view map[string]any
	if view, err = PublicView(inject, teamID); err != nil {
		err = fiber.ErrInternalServerError
		return
	}

	view["id"] = injectID
	view["available"] = Available(inject, time.Now())
	err = ctx.JSON(view)
	return
}
