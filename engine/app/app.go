package app

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/app/api"
	"github.com/z46-dev/tallyscore/engine/config"
)

// Init creates the HTTP application and starts its listener.
func Init(log *golog.Logger) (err error) {
	var (
		app            *fiber.App = fiber.New(fiber.Config{BodyLimit: 32 * 1024 * 1024})
		allowedOrigins []string
	)

	for origin := range strings.SplitSeq(config.Conf.WebServer.AllowedOrigins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowedOrigins = append(allowedOrigins, origin)
		}
	}

	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"http://localhost:5500", "http://127.0.0.1:5500", "http://[::1]:5500"}
	}

	app.Use(securityHeaders(allowedOrigins))
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodOptions},
		AllowHeaders: []string{fiber.HeaderAuthorization, fiber.HeaderContentType},
	}))

	if err = api.Init(app, log); err != nil {
		return
	}

	log.Infof("Starting the web server on %s\n", config.Conf.WebServer.BindAddress)

	var listenConfig fiber.ListenConfig
	if config.Conf.WebServer.TLS_Directory != "" {
		var (
			certPath, keyPath string
			found             bool
		)

		if certPath, keyPath, found = discoverTLSKeys(config.Conf.WebServer.TLS_Directory); !found {
			err = errors.New("TLS certificate and private key were not found in the configured directory")
			return
		}

		listenConfig.CertFile = certPath
		listenConfig.CertKeyFile = keyPath
	}

	err = app.Listen(config.Conf.WebServer.BindAddress, listenConfig)
	return
}

// securityHeaders adds response headers that constrain browser behavior.
func securityHeaders(allowedOrigins []string) fiber.Handler {
	var connectSources []string = append([]string{"'self'"}, allowedOrigins...)
	var connectSrc string = strings.Join(connectSources, " ")
	return func(c fiber.Ctx) (err error) {
		c.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src "+connectSrc+"; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "same-origin")
		err = c.Next()
		return
	}
}
