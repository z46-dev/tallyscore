package v1

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
)

var log *golog.Logger

// Init registers version 1 API routes.
func Init(apiGroup fiber.Router, _log *golog.Logger) {
	var v1 fiber.Router = apiGroup.Group("/v1")
	log = _log

	v1.Get("/health", Health)
}

// Health reports the API's health status.
func Health(ctx fiber.Ctx) (err error) {
	err = ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"nominal": true,
	})

	return
}
