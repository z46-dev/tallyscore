package submissions

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

// Get returns the current attempt and its history while withholding unpublished grades.
func Get(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		user     *db.User
	)

	if user, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	var inject *config.InjectConfig
	if inject, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}
	var assignment *db.TeamInject
	if assignment, err = db.TeamInjects.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if assignment == nil {
		return fiber.ErrNotFound
	}

	var submission *db.InjectSubmission
	if submission, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	}

	var attempts []db.InjectAttempt = make([]db.InjectAttempt, 0)
	if submission != nil && submission.Attempts != "" {
		if err = json.Unmarshal([]byte(submission.Attempts), &attempts); err != nil {
			return fiber.ErrInternalServerError
		}
	}
	var currentAttempt bool = submission != nil && !submission.SubmittedAt.IsZero() && submission.AttemptNumber == assignment.AttemptNumber
	if submission != nil && !submission.SubmittedAt.IsZero() && !currentAttempt {
		attempts = append(attempts, attemptFromSubmission(submission))
	}
	var responseAttempts []fiber.Map = publicAttempts(attempts, user.Grader)

	if user.Grader {
		var graderResponse fiber.Map = fiber.Map{
			"submitted":      currentAttempt,
			"attempt_number": assignment.AttemptNumber,
			"attempts":       responseAttempts,
		}
		if currentAttempt || inject.ExternalGrading != nil && submission != nil {
			graderResponse["submitted_by"] = submission.SubmittedBy
			graderResponse["response"] = submission.Response
			graderResponse["file_name"] = submission.FileName
			graderResponse["file_url"] = fileURL(teamID, injectID)
			graderResponse["score"] = submission.Score
			graderResponse["graded"] = submission.Graded
			graderResponse["published"] = submission.Published
			graderResponse["feedback"] = submission.Feedback
			if submission.ManualScores != "" {
				var manualScores map[string]float64
				if err = json.Unmarshal([]byte(submission.ManualScores), &manualScores); err != nil {
					return fiber.ErrInternalServerError
				}
				graderResponse["manual_scores"] = manualScores
			}
		}
		if currentAttempt && !submission.SubmittedAt.IsZero() {
			graderResponse["submitted_at"] = submission.SubmittedAt.UTC()
		}
		err = ctx.JSON(graderResponse)
		return
	}

	var teamResponse fiber.Map = fiber.Map{
		"submitted":      currentAttempt,
		"attempt_number": assignment.AttemptNumber,
		"attempts":       responseAttempts,
	}
	if currentAttempt {
		if inject.Quiz != nil {
			teamResponse["response"] = submission.Response
		}
		if submission.FileName != "" {
			teamResponse["file_name"] = submission.FileName
			teamResponse["file_url"] = fileURL(teamID, injectID)
		}
		teamResponse["submitted_at"] = submission.SubmittedAt.UTC()
	}
	if submission != nil && submission.Published {
		teamResponse["graded"] = submission.Graded
		teamResponse["score"] = submission.Score
		teamResponse["published"] = submission.Published
		teamResponse["feedback"] = submission.Feedback
	}
	err = ctx.JSON(teamResponse)
	return
}

func attemptFromSubmission(submission *db.InjectSubmission) (attempt db.InjectAttempt) {
	attempt = db.InjectAttempt{
		AttemptNumber: submission.AttemptNumber,
		SubmittedBy:   submission.SubmittedBy,
		SubmittedAt:   submission.SubmittedAt.UTC(),
		Response:      submission.Response,
		FileName:      submission.FileName,
		FilePath:      submission.FilePath,
		Score:         submission.Score,
		Graded:        submission.Graded,
		Published:     submission.Published,
		Feedback:      submission.Feedback,
	}
	return
}

func publicAttempts(attempts []db.InjectAttempt, grader bool) (result []fiber.Map) {
	result = make([]fiber.Map, 0, len(attempts))
	for _, attempt := range attempts {
		var response fiber.Map = fiber.Map{
			"attempt_number": attempt.AttemptNumber,
			"submitted_by":   attempt.SubmittedBy,
			"submitted_at":   attempt.SubmittedAt.UTC(),
			"response":       attempt.Response,
			"file_name":      attempt.FileName,
		}
		if grader || attempt.Published {
			response["score"] = attempt.Score
			response["graded"] = attempt.Graded
			response["published"] = attempt.Published
			response["feedback"] = attempt.Feedback
		}
		result = append(result, response)
	}

	return
}

func fileURL(teamID, injectID string) string {
	return "/api/v1/teams/" + teamID + "/injects/" + injectID + "/submissions/file"
}

// File serves uploaded work to the assigned team and authenticated graders.
func File(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
	)

	if _, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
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
