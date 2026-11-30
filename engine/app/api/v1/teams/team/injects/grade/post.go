package grade

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
	"github.com/z46-dev/tallyscore/engine/injects"
)

type gradeRequest struct {
	Score        *float64           `json:"score"`
	Feedback     string             `json:"feedback"`
	Published    bool               `json:"published"`
	ManualScores map[string]float64 `json:"manual_scores"`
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

	var injectConfig *config.InjectConfig
	if injectConfig, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	var (
		submission       *db.InjectSubmission
		createSubmission bool
	)
	if submission, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if submission == nil {
		if injectConfig.ExternalGrading == nil {
			err = fiber.ErrNotFound
			return
		}

		submission = &db.InjectSubmission{ID: teamID + "/" + injectID, TeamID: teamID, InjectID: injectID, Response: "{}"}
		createSubmission = true
	}
	if injectConfig.ExternalGrading == nil && !createSubmission {
		var assignment *db.TeamInject
		if assignment, err = db.TeamInjects.Select(teamID + "/" + injectID); err != nil {
			return fiber.ErrInternalServerError
		} else if assignment == nil || submission.SubmittedAt.IsZero() || submission.AttemptNumber != assignment.AttemptNumber {
			err = fiber.NewError(fiber.StatusConflict, "the current attempt has not been submitted")
			return
		}
	}

	var request gradeRequest
	if err = ctx.Bind().Body(&request); err != nil || request.Score == nil || math.IsNaN(*request.Score) || math.IsInf(*request.Score, 0) {
		err = fiber.NewError(fiber.StatusBadRequest, "score and feedback are required")
		return
	}

	var minimum, maximum float64 = injects.ScoreBounds(injectConfig)
	if *request.Score < minimum || *request.Score > maximum {
		err = fiber.NewError(fiber.StatusBadRequest, "score is outside the configured range")
		return
	}
	if injectConfig.Quiz != nil {
		for questionKey, points := range request.ManualScores {
			var questionID int
			if questionID, err = strconv.Atoi(questionKey); err != nil || questionID < 0 || questionID >= len(injectConfig.Quiz.Questions) || injectConfig.Quiz.Questions[questionID].TextInput == nil {
				err = fiber.NewError(fiber.StatusBadRequest, "manual points can only be assigned to written response questions")
				return
			}
			var questionPoints float64 = injectConfig.Quiz.Questions[questionID].TextInput.Points
			if math.IsNaN(points) || math.IsInf(points, 0) || points < math.Min(0, questionPoints) || points > math.Max(0, questionPoints) {
				err = fiber.NewError(fiber.StatusBadRequest, "manual points are outside the question's configured range")
				return
			}
		}
	}
	if createSubmission {
		if err = db.SaveInjectSubmission(submission); err != nil {
			err = fiber.ErrInternalServerError
			return
		}
	}
	if injectConfig.Quiz != nil {
		var manualScores []byte
		if manualScores, err = json.Marshal(request.ManualScores); err != nil {
			return fiber.ErrBadRequest
		}
		submission.ManualScores = string(manualScores)
	}

	if err = db.PostInjectGrade(submission, *request.Score, request.Feedback, user.Username, request.Published); err != nil {
		err = fiber.ErrInternalServerError
		return
	}

	err = ctx.JSON(fiber.Map{"graded": true, "published": submission.Published})
	return
}
