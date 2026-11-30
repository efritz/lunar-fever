// Command server is the release server behind www.lunarfever.com. It takes the files that
// scripts/release.sh uploads, serves them under /assets, where a running game looks for an
// update, and links the current release of each platform from its front page.
package main

import (
	"crypto/subtle"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	// uploadDir is where the persistent disk is mounted (render.yaml).
	uploadDir = "/var/data"
	address   = ":8080"
)

func main() {
	authPassword := os.Getenv("AUTH_PASSWORD")
	if authPassword == "" {
		slog.Warn("AUTH_PASSWORD not set in environment")
	}

	if err := newServer(uploadDir, authPassword).Start(address); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// newServer returns a server that keeps its files in dir and asks authPassword of an upload.
func newServer(dir, authPassword string) *echo.Echo {
	// Any user name is accepted: the password alone guards uploads.
	auth := middleware.BasicAuth(func(_ *echo.Context, _, password string) (bool, error) {
		return subtle.ConstantTimeCompare([]byte(password), []byte(authPassword)) == 1, nil
	})

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())

	e.GET("/", index(dir))
	e.POST("/upload", upload(dir), auth)
	e.StaticFS("/assets", os.DirFS(dir))

	return e
}

func upload(dir string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		header, err := c.FormFile("file")
		if err != nil {
			return echo.ErrBadRequest.Wrap(err)
		}

		src, err := header.Open()
		if err != nil {
			return err
		}
		defer src.Close()

		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return err
		}

		dst, err := os.Create(filepath.Join(dir, header.Filename))
		if err != nil {
			return err
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			return err
		}

		return c.String(http.StatusOK, "File uploaded successfully")
	}
}
