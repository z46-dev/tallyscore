package injects

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// List returns injects assigned to a team without answer keys.
func List(ctx fiber.Ctx) (err error) {
	var (
		teamID string = ctx.Params("teamID")
		user   *db.User
	)

	if user, err = AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	var team *config.TeamConfig
	if team = config.Conf.Teams[teamID]; team == nil {
		err = fiber.ErrNotFound
		return
	}

	var result []map[string]any = make([]map[string]any, 0, len(team.Injects))
	for _, injectID := range team.Injects {
		var inject *config.InjectConfig
		if inject = config.Conf.Injects[injectID]; inject == nil {
			continue
		}

		if !user.Grader && !Available(inject, time.Now()) {
			result = append(result, map[string]any{
				"id":           injectID,
				"name":         inject.Name,
				"description":  inject.Description,
				"available":    false,
				"availability": inject.Availability,
			})

			continue
		}

		var view map[string]any
		if user.Grader {
			view, err = GraderView(inject, teamID)
		} else {
			view, err = PublicView(inject, teamID)
		}
		if err != nil {
			return fiber.ErrInternalServerError
		}

		view["id"] = injectID
		view["available"] = true
		result = append(result, view)
	}

	err = ctx.JSON(result)
	return
}
