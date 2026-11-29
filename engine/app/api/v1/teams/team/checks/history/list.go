package history

import (
	"sort"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/db"
)

type checkEvent struct {
	EventID   int       `json:"event_id"`
	CheckID   string    `json:"check_id"`
	State     string    `json:"state"`
	Timestamp time.Time `json:"timestamp"`
	Score     float64   `json:"score"`
}

// List returns a team's check events within the requested duration, newest first.
func List(ctx fiber.Ctx) (err error) {
	var duration time.Duration
	if duration, err = time.ParseDuration(ctx.Query("duration")); err != nil || duration <= 0 {
		err = ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "duration must be a positive Go duration, for example 24h or 30m",
		})
		return
	}

	var team *db.Team
	if team, err = db.Teams.Select(ctx.Params("teamID")); err != nil {
		err = fiber.NewError(fiber.StatusInternalServerError, "could not load team")
		return
	} else if team == nil {
		err = ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "team not found"})
		return
	}

	var events []*db.CheckResult
	if events, err = db.CheckResultsSince(team.ID, time.Now().UTC().Add(-duration)); err != nil {
		err = fiber.NewError(fiber.StatusInternalServerError, "could not load check history")
		return
	}

	sort.Slice(events, func(left, right int) bool {
		if events[left].Timestamp.Equal(events[right].Timestamp) {
			return events[left].ID > events[right].ID
		}

		return events[left].Timestamp.After(events[right].Timestamp)
	})

	var result []checkEvent = make([]checkEvent, 0, len(events))
	for _, event := range events {
		result = append(result, checkEvent{
			EventID:   event.ID,
			CheckID:   event.CheckID,
			State:     event.Result,
			Timestamp: event.Timestamp.UTC(),
			Score:     event.Score,
		})
	}

	err = ctx.JSON(result)
	return
}
