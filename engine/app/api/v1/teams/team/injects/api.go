package injects

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
)

// Init registers authenticated team inject routes.
func Init(router fiber.Router) {
	router.Get("/:teamID/injects", auth.Require, List)
	router.Get("/:teamID/injects/:injectID", auth.Require, Get)
}
