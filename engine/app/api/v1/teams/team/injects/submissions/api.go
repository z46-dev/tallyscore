package submissions

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
)

// Init registers team submission and grader file access routes.
func Init(router fiber.Router) {
	router.Get("/:teamID/injects/:injectID/submissions", auth.Require, Get)
	router.Post("/:teamID/injects/:injectID/submissions", auth.Require, Submit)
	router.Get("/:teamID/injects/:injectID/submissions/file", auth.Require, File)
}
