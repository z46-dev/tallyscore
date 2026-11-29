package teams

import (
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/db"
)

// List returns configured teams and their current scores.
func List(ctx fiber.Ctx) (err error) {
	var teams []*db.Team
	if teams, err = db.Teams.SelectAll(); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "could not load teams")
	}

	sort.Slice(teams, func(left, right int) bool {
		return teams[left].ID < teams[right].ID
	})

	err = ctx.JSON(teams)
	return
}
