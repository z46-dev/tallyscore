package v1

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/app/api/auth"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/checks"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/groups"
	"github.com/z46-dev/tallyscore/engine/app/api/v1/teams"
)

// Init registers version 1 API routes.
func Init(apiGroup fiber.Router, _log *golog.Logger) (err error) {
	var v1 fiber.Router = apiGroup.Group("/v1")

	if err = auth.Init(v1); err != nil {
		return
	}

	v1.Get("/health", Health)
	teams.Init(v1)
	groups.Init(v1)
	checks.Init(v1)
	return
}

// Health reports the API's health status.
func Health(ctx fiber.Ctx) (err error) {
	err = ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"nominal": true,
	})

	return
}
