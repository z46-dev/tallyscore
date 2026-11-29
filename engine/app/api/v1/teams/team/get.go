package team

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Get returns one team and its current score.
func Get(ctx fiber.Ctx) (err error) {
	var team *db.Team
	if team, err = db.Teams.Select(ctx.Params("teamID")); err != nil {
		err = fiber.NewError(fiber.StatusInternalServerError, "could not load team")
		return
	}

	if team == nil {
		err = ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "team not found"})
		return
	}

	err = ctx.JSON(team)
	return
}
