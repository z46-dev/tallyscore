package groups

import (
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/views"
	"github.com/z46-dev/tallyscore/engine/config"
)

// List returns all configured group templates without their data maps.
func List(ctx fiber.Ctx) (err error) {
	var groupIDs []string
	for groupID := range config.Conf.Checks.Groups {
		groupIDs = append(groupIDs, groupID)
	}

	sort.Strings(groupIDs)

	var result []views.Group = make([]views.Group, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		result = append(result, views.GroupView(config.Conf.Checks.Groups[groupID], groupID))
	}

	err = ctx.JSON(result)
	return
}
