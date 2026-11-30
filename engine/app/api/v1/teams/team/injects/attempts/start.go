package attempts

import (
	"time"

	"github.com/gofiber/fiber/v3"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Start advances an assignment to a new submission attempt.
func Start(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		user     *db.User
	)

	if user, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
		return
	} else if user.Grader {
		err = fiber.ErrForbidden
		return
	}

	var inject = (*config.InjectConfig)(nil)
	if inject, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	} else if !inject.AllowMultipleAttempts || inject.ExternalGrading != nil {
		err = fiber.ErrForbidden
		return
	}

	if !teaminjects.Available(inject, time.Now()) {
		err = fiber.NewError(fiber.StatusConflict, "inject is outside its submission window")
		return
	}

	var submission *db.InjectSubmission
	if submission, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if submission == nil || submission.SubmittedAt.IsZero() {
		err = fiber.NewError(fiber.StatusConflict, "submit the current attempt before starting another")
		return
	}

	var assignment *db.TeamInject
	if assignment, err = db.TeamInjects.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if assignment == nil {
		return fiber.ErrNotFound
	} else if submission.AttemptNumber != assignment.AttemptNumber {
		err = fiber.NewError(fiber.StatusConflict, "a new attempt has already started")
		return
	}

	if assignment, err = db.StartNewInjectAttempt(teamID, injectID); err != nil {
		return fiber.ErrInternalServerError
	}

	err = ctx.JSON(fiber.Map{"attempt_number": assignment.AttemptNumber, "started_at": assignment.StartedAt})
	return
}
