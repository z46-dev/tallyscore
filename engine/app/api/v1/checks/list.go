package checks

import (
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/views"
	"github.com/z46-dev/tallyscore/engine/config"
)

// List returns all configured checks with their template path IDs.
func List(ctx fiber.Ctx) (err error) {
	var result []views.Check = make([]views.Check, 0)
	for groupID, group := range config.Conf.Checks.Groups {
		appendChecks(&result, group, groupID)
	}

	sort.Slice(result, func(left, right int) bool {
		return result[left].ID < result[right].ID
	})

	err = ctx.JSON(result)
	return
}

func appendChecks(result *[]views.Check, group *config.GroupConfig, groupID string) {
	for checkID, check := range group.Checks {
		*result = append(*result, views.CheckView(check, groupID+"/"+checkID))
	}

	for subgroupID, subgroup := range group.Groups {
		appendChecks(result, subgroup, groupID+"/"+subgroupID)
	}
}
