package checks

import (
	"sort"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/views"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

type (
	latestResult struct {
		State     string    `json:"state"`
		Timestamp time.Time `json:"timestamp"`
		Score     float64   `json:"score"`
	}

	teamCheck struct {
		views.Check
		LatestResult *latestResult `json:"latest_result,omitempty"`
	}
)

// List returns a team's instantiated checks and their latest results.
func List(ctx fiber.Ctx) (err error) {
	var (
		teamID string = ctx.Params("teamID")
		team   *db.Team
	)

	if team, err = db.Teams.Select(teamID); err != nil {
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

	var (
		latest map[string]*db.CheckResult = make(map[string]*db.CheckResult)
		events []*db.CheckResult
	)

	if events, err = db.CheckResults.SelectAll(); err != nil {
		err = fiber.NewError(fiber.StatusInternalServerError, "could not load check results")
		return
	}

	for _, event := range events {
		if event.TeamID != teamID {
			continue
		}

		if previous, ok := latest[event.CheckID]; !ok || event.Timestamp.After(previous.Timestamp) || (event.Timestamp.Equal(previous.Timestamp) && event.ID > previous.ID) {
			latest[event.CheckID] = event
		}
	}

	var result []teamCheck = make([]teamCheck, 0)
	for _, groupID := range teamConfig.Groups {
		appendChecks(&result, config.Conf.Checks.Groups[groupID], teamID+"/"+groupID, latest)
	}

	sort.Slice(result, func(left, right int) bool {
		return result[left].ID < result[right].ID
	})

	err = ctx.JSON(result)
	return
}

func appendChecks(result *[]teamCheck, group *config.GroupConfig, groupID string, latest map[string]*db.CheckResult) {
	for checkID, check := range group.Checks {
		var (
			id   string = groupID + "/" + checkID
			view teamCheck
		)

		view.Check = views.CheckView(check, id)
		if event := latest[id]; event != nil {
			view.LatestResult = &latestResult{
				State:     event.Result,
				Timestamp: event.Timestamp.UTC(),
				Score:     event.Score,
			}
		}

		*result = append(*result, view)
	}

	for subgroupID, subgroup := range group.Groups {
		appendChecks(result, subgroup, groupID+"/"+subgroupID, latest)
	}
}
