package submissions

import (
	"github.com/gofiber/fiber/v3"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Get returns only submission presence until a grader publishes the grade.
func Get(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		user     *db.User
	)

	if user, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	if _, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	var submission *db.InjectSubmission
	if submission, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	}

	if submission == nil {
		err = ctx.JSON(fiber.Map{"submitted": false})
		return
	}

	if user.Grader {
		err = ctx.JSON(fiber.Map{
			"submitted":    true,
			"submitted_by": submission.SubmittedBy,
			"submitted_at": submission.SubmittedAt.UTC(),
			"response":     submission.Response,
			"file_name":    submission.FileName,
			"file_url":     fileURL(teamID, injectID),
			"score":        submission.Score,
			"graded":       submission.Graded,
			"published":    submission.Published,
			"feedback":     submission.Feedback,
		})
		return
	}

	if !submission.Published {
		err = ctx.JSON(fiber.Map{"submitted": true})
		return
	}

	err = ctx.JSON(fiber.Map{
		"submitted":    true,
		"submitted_at": submission.SubmittedAt.UTC(),
		"graded":       submission.Graded,
		"score":        submission.Score,
		"feedback":     submission.Feedback,
	})

	return
}

func fileURL(teamID, injectID string) string {
	return "/api/v1/teams/" + teamID + "/injects/" + injectID + "/submissions/file"
}

// File serves uploaded work to graders only.
func File(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		user     *db.User
	)

	if user, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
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
	} else if submission == nil || submission.FilePath == "" {
		err = fiber.ErrNotFound
		return
	}

	err = teaminjects.SendLocalFile(ctx, submission.FilePath)
	return
}
