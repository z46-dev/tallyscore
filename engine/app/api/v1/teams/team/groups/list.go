package groups

import (
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/views"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// List returns the selected group trees expanded with this team's path IDs.
func List(ctx fiber.Ctx) (err error) {
	var teamID string = ctx.Params("teamID")
	if team, selectErr := db.Teams.Select(teamID); selectErr != nil {
		err = fiber.NewError(fiber.StatusInternalServerError, "could not load team")
		return
	} else if team == nil {
		err = ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "team not found"})
		return
	}

	var teamConfig *config.TeamConfig = config.Conf.Teams[teamID]
	if teamConfig == nil {
		err = ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "team configuration not found"})
		return
	}

	var groupIDs []string = append([]string(nil), teamConfig.Groups...)
	sort.Strings(groupIDs)

	var result []views.Group = make([]views.Group, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		result = append(result, views.GroupView(config.Conf.Checks.Groups[groupID], teamID+"/"+groupID))
	}

	err = ctx.JSON(result)
	return
}
