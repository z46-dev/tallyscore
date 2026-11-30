package instructions

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
)

// Init registers the authenticated inject instruction file route.
func Init(router fiber.Router) {
	router.Get("/:teamID/injects/:injectID/instructions", auth.Require, Get)
}
