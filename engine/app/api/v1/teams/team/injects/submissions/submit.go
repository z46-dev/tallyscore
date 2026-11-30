package submissions

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	teaminjects "github.com/z46-dev/tallyscore/engine/app/api/v1/teams/team/injects"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
	"github.com/z46-dev/tallyscore/engine/injects"
)

type submissionRequest struct {
	Answers map[string]json.RawMessage `json:"answers"`
}

// Submit accepts a team response or document and runs automatic quiz grading when possible.
func Submit(ctx fiber.Ctx) (err error) {
	var (
		teamID   string = ctx.Params("teamID")
		injectID string = ctx.Params("injectID")
		user     *db.User
		inject   *config.InjectConfig
	)

	if user, err = teaminjects.AuthorizeTeam(ctx, teamID); err != nil {
		return
	}

	if user.Grader {
		err = fiber.ErrForbidden
		return
	}

	if inject, err = teaminjects.AssignedInject(teamID, injectID); err != nil {
		return
	}

	if !teaminjects.Available(inject, time.Now()) {
		err = fiber.NewError(fiber.StatusConflict, "inject is outside its submission window")
		return
	}
	if inject.ExternalGrading != nil {
		err = fiber.NewError(fiber.StatusBadRequest, "this inject does not accept submissions")
		return
	}

	var assignment *db.TeamInject
	if assignment, err = db.TeamInjects.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if assignment == nil {
		return fiber.ErrNotFound
	}
	if inject.Quiz != nil && inject.Quiz.TimeLimitSeconds > 0 {
		if assignment.StartedAt.IsZero() {
			err = fiber.NewError(fiber.StatusConflict, "open the quiz before submitting answers")
			return
		} else if time.Since(assignment.StartedAt) > time.Duration(inject.Quiz.TimeLimitSeconds)*time.Second {
			err = fiber.NewError(fiber.StatusConflict, "quiz time limit has expired")
			return
		}
	} else if assignment.AttemptNumber == 0 {
		if assignment, err = db.StartInject(teamID, injectID); err != nil {
			return fiber.ErrInternalServerError
		}
	}

	var previous *db.InjectSubmission
	if previous, err = db.InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
		return fiber.ErrInternalServerError
	} else if previous != nil && !previous.SubmittedAt.IsZero() {
		if !inject.AllowMultipleAttempts {
			err = fiber.NewError(fiber.StatusConflict, "multiple attempts are not allowed")
			return
		} else if previous.AttemptNumber >= assignment.AttemptNumber {
			err = fiber.NewError(fiber.StatusConflict, "start a new attempt before submitting again")
			return
		}
	}

	var submission db.InjectSubmission = db.InjectSubmission{
		ID:            teamID + "/" + injectID,
		TeamID:        teamID,
		InjectID:      injectID,
		SubmittedBy:   user.Username,
		SubmittedAt:   time.Now().UTC(),
		Response:      "{}",
		AttemptNumber: assignment.AttemptNumber,
	}

	var newFilePath string
	switch {
	case inject.Quiz != nil:
		var request submissionRequest
		if err = ctx.Bind().Body(&request); err != nil {
			err = fiber.NewError(fiber.StatusBadRequest, "invalid quiz submission")
			return
		}

		if request.Answers == nil {
			err = fiber.NewError(fiber.StatusBadRequest, "quiz answers are required")
			return
		}

		var answers []byte
		if answers, err = json.Marshal(request.Answers); err != nil {
			return fiber.ErrBadRequest
		}

		submission.Response = string(answers)
		var needsManual bool
		if submission.Score, needsManual, err = injects.Autograde(inject.Quiz, answers); err != nil {
			err = fiber.NewError(fiber.StatusBadRequest, err.Error())
			return
		}

		submission.Graded = !needsManual
	case inject.DocumentUpload != nil:
		var file *multipart.FileHeader
		if file, err = ctx.FormFile("file"); err != nil {
			err = fiber.NewError(fiber.StatusBadRequest, "a file is required")
			return
		}

		if err = saveSubmissionFile(ctx, file, inject.DocumentUpload, &submission, &newFilePath); err != nil {
			return
		}
	default:
		err = fiber.ErrInternalServerError
		return
	}

	if previous != nil {
		submission.Attempts = previous.Attempts
		if !previous.SubmittedAt.IsZero() {
			var attempts []db.InjectAttempt
			if previous.Attempts != "" {
				if err = json.Unmarshal([]byte(previous.Attempts), &attempts); err != nil {
					if newFilePath != "" {
						_ = os.Remove(newFilePath)
					}

					return fiber.ErrInternalServerError
				}
			}
			attempts = append(attempts, attemptFromSubmission(previous))
			var encodedAttempts []byte
			if encodedAttempts, err = json.Marshal(attempts); err != nil {
				if newFilePath != "" {
					_ = os.Remove(newFilePath)
				}

				return fiber.ErrInternalServerError
			}
			submission.Attempts = string(encodedAttempts)
		}
	}

	if err = db.SaveInjectSubmission(&submission); err != nil {
		if newFilePath != "" {
			_ = os.Remove(newFilePath)
		}

		return fiber.ErrInternalServerError
	}

	if previous != nil && previous.FilePath != "" && previous.FilePath != newFilePath && !inject.AllowMultipleAttempts {
		_ = os.Remove(previous.FilePath)
	}

	err = ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"submitted": true})
	return
}

func saveSubmissionFile(ctx fiber.Ctx, file *multipart.FileHeader, cfg *config.DocumentUploadConfig, submission *db.InjectSubmission, savedPath *string) (err error) {
	if file.Size > cfg.MaxFileSizeBytes {
		err = fiber.NewError(fiber.StatusRequestEntityTooLarge, "file exceeds the configured maximum size")
		return
	}

	var (
		extension string = strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Filename), "."))
		allowed   bool
	)

	for _, candidate := range cfg.AllowedFileTypes {
		if strings.EqualFold(strings.TrimPrefix(candidate, "."), extension) {
			allowed = true
			break
		}
	}

	if !allowed {
		err = fiber.NewError(fiber.StatusBadRequest, "file type is not allowed")
		return
	}

	var randomID [16]byte
	if _, err = rand.Read(randomID[:]); err != nil {
		return
	}

	if err = os.MkdirAll("./inject_uploads", 0700); err != nil {
		return
	}

	*savedPath = filepath.Join("inject_uploads", hex.EncodeToString(randomID[:])+"."+extension)
	if err = ctx.SaveFile(file, *savedPath); err != nil {
		err = fmt.Errorf("could not store submission file: %w", err)
		return
	}

	submission.FileName = filepath.Base(file.Filename)
	submission.FilePath = *savedPath
	return
}
