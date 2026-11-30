package injects

import (
	"errors"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// SendLocalFile streams a server-side file without passing its path through Fiber's URL-based file server.
func SendLocalFile(ctx fiber.Ctx, path string) (err error) {
	var file *os.File
	if file, err = os.Open(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = fiber.ErrNotFound
		} else {
			err = fiber.ErrInternalServerError
		}

		return
	}

	var info os.FileInfo
	if info, err = file.Stat(); err != nil {
		_ = file.Close()
		err = fiber.ErrInternalServerError
		return
	} else if !info.Mode().IsRegular() {
		_ = file.Close()
		err = fiber.ErrNotFound
		return
	}

	if contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path))); contentType != "" {
		ctx.Set(fiber.HeaderContentType, contentType)
	} else {
		ctx.Set(fiber.HeaderContentType, "application/octet-stream")
	}

	err = ctx.SendStream(file, int(info.Size()))
	return
}
