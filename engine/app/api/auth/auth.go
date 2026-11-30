package auth

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

var jwtMiddleware fiber.Handler

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      userView  `json:"user"`
}

type userView struct {
	Username string   `json:"username"`
	FullName string   `json:"full_name"`
	Grader   bool     `json:"grader"`
	Teams    []string `json:"teams"`
}

// Init registers public login and prepares JWT validation for protected routes.
func Init(router fiber.Router) (err error) {
	var key []byte
	if key, err = loadSigningKey(config.Conf.Database.FilePath + ".jwt-secret"); err != nil {
		return
	}
	jwtMiddleware = jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{JWTAlg: jwtware.HS256, Key: key},
		Claims:     &jwt.RegisteredClaims{},
		ParserOptions: []jwt.ParserOption{
			jwt.WithValidMethods([]string{jwtware.HS256}),
			jwt.WithExpirationRequired(),
		},
		ErrorHandler: func(_ fiber.Ctx, _ error) error { return fiber.ErrUnauthorized },
		SuccessHandler: func(ctx fiber.Ctx) error {
			ctx.Set("Cache-Control", "no-store")
			var token *jwt.Token = jwtware.FromContext(ctx)
			var claims *jwt.RegisteredClaims
			var ok bool
			if claims, ok = token.Claims.(*jwt.RegisteredClaims); !ok {
				return fiber.ErrUnauthorized
			}
			var user *db.User
			var selectErr error
			if user, selectErr = db.Users.Select(claims.Subject); selectErr != nil {
				return fiber.ErrInternalServerError
			} else if user == nil || user.Disabled {
				return fiber.ErrUnauthorized
			}
			ctx.Locals("user", user)
			return ctx.Next()
		},
	})
	router.Post("/auth/login", login(key))
	router.Get("/auth/me", Require, Me)
	return
}

// loadSigningKey reuses the engine's persisted JWT key so valid sessions survive restarts.
func loadSigningKey(path string) (key []byte, err error) {
	if key, err = os.ReadFile(path); err == nil {
		if len(key) != 32 {
			err = fmt.Errorf("JWT signing key at %s must contain 32 bytes", path)
		}

		return
	} else if !errors.Is(err, os.ErrNotExist) {
		return
	}

	key = make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return
	}

	var file *os.File
	if file, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return
		}

		if key, err = os.ReadFile(path); err == nil && len(key) != 32 {
			err = fmt.Errorf("JWT signing key at %s must contain 32 bytes", path)
		}

		return
	}

	if _, err = file.Write(key); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return
	} else if err = file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return
	} else if err = file.Close(); err != nil {
		_ = os.Remove(path)
		return
	}

	return
}

// Me returns the authenticated user's safe profile and team assignments.
func Me(ctx fiber.Ctx) (err error) {
	var user *db.User = User(ctx)
	var teams []string
	if err = json.Unmarshal([]byte(user.Teams), &teams); err != nil {
		return fiber.ErrInternalServerError
	}
	err = ctx.JSON(userView{Username: user.Username, FullName: user.FullName, Grader: user.Grader, Teams: teams})
	return
}

// Require validates a bearer token and loads its active database user.
func Require(ctx fiber.Ctx) (err error) {
	if jwtMiddleware == nil {
		err = fiber.ErrInternalServerError
		return
	}
	err = jwtMiddleware(ctx)
	return
}

// User returns the authenticated user installed by Require.
func User(ctx fiber.Ctx) (user *db.User) {
	user, _ = ctx.Locals("user").(*db.User)
	return
}

// login checks the supplied password and issues a short-lived signed token.
func login(key []byte) fiber.Handler {
	return func(ctx fiber.Ctx) (err error) {
		ctx.Set("Cache-Control", "no-store")
		var request loginRequest
		if err = ctx.Bind().Body(&request); err != nil {
			err = fiber.NewError(fiber.StatusBadRequest, "invalid login request")
			return
		}
		var user *db.User
		if user, err = db.AuthenticateUser(request.Username, request.Password); err != nil {
			err = fiber.ErrInternalServerError
			return
		} else if user == nil {
			err = fiber.ErrUnauthorized
			return
		}
		var expires time.Time = time.Now().UTC().Add(8 * time.Hour)
		var token *jwt.Token = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   user.Username,
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(expires),
		})
		var signed string
		if signed, err = token.SignedString(key); err != nil {
			err = fmt.Errorf("could not issue login token: %w", err)
			return
		}
		var teams []string
		if err = json.Unmarshal([]byte(user.Teams), &teams); err != nil {
			return fiber.ErrInternalServerError
		}
		err = ctx.JSON(loginResponse{
			Token:     signed,
			ExpiresAt: expires,
			User:      userView{Username: user.Username, FullName: user.FullName, Grader: user.Grader, Teams: teams},
		})
		return
	}
}
