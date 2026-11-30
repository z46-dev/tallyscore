package attempts

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
)

// Init registers the route for starting a new inject attempt.
func Init(router fiber.Router) {
	router.Post("/:teamID/injects/:injectID/attempts", auth.Require, Start)
}
