package grade

import (
	"math"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
	"github.com/z46-dev/tallyscore/engine/injects"
)

type gradeRequest struct {
	Score     *float64 `json:"score"`
	Feedback  string   `json:"feedback"`
	Published bool     `json:"published"`
}

// Post records a grader's score and controls whether the team can see it.
func Post(ctx fiber.Ctx) (err error) {
	var (
		teamID   string   = ctx.Params("teamID")
		injectID string   = ctx.Params("injectID")
		user     *db.User = auth.User(ctx)
	)

	if user == nil {
		err = fiber.ErrUnauthorized
		return
	} else if !user.Grader {
		err = fiber.ErrForbidden
		return
	}

	if _, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	var submission *db.InjectSubmission
	if submission, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if submission == nil {
		err = fiber.ErrNotFound
		return
	}

	var request gradeRequest
	if err = ctx.Bind().Body(&request); err != nil || request.Score == nil || math.IsNaN(*request.Score) || math.IsInf(*request.Score, 0) {
		err = fiber.NewError(fiber.StatusBadRequest, "score and feedback are required")
		return
	}

	var injectConfig *config.InjectConfig
	if injectConfig, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	var minimum, maximum float64 = injects.ScoreBounds(injectConfig)
	if *request.Score < minimum || *request.Score > maximum {
		err = fiber.NewError(fiber.StatusBadRequest, "score is outside the configured range")
		return
	}

	if err = db.PostInjectGrade(submission, *request.Score, request.Feedback, user.Username, request.Published); err != nil {
		err = fiber.ErrInternalServerError
		return
	}

	err = ctx.JSON(fiber.Map{"graded": true, "published": submission.Published})
	return
}
