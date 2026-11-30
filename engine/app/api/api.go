package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/z46-dev/golog"
	v1 "github.com/z46-dev/tallyscore/engine/app/api/v1"
)

// Init registers API routes on the application.
func Init(app *fiber.App, _log *golog.Logger) (err error) {
	var apiGroup fiber.Router = app.Group("/api")
	err = v1.Init(apiGroup, _log)
	return
}
