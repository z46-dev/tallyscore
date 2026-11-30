package grade

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
)

// Init registers the grader-only grade posting route.
func Init(router fiber.Router) {
	router.Post("/:teamID/injects/:injectID/grade", auth.Require, Post)
}
