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
	uploadDir = "/var/data"
	address   = ":8080"
)

func main() {
	authPassword := os.Getenv("AUTH_PASSWORD")
	if authPassword == "" {
		slog.Warn("AUTH_PASSWORD not set in environment")
	}

	// Any user name is accepted: the password alone guards uploads.
	auth := middleware.BasicAuth(func(_ *echo.Context, _, password string) (bool, error) {
		return subtle.ConstantTimeCompare([]byte(password), []byte(authPassword)) == 1, nil
	})

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello World")
	})
	e.POST("/upload", upload, auth)
	e.StaticFS("/assets", os.DirFS(uploadDir))

	if err := e.Start(address); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func upload(c *echo.Context) error {
	header, err := c.FormFile("file")
	if err != nil {
		return echo.ErrBadRequest.Wrap(err)
	}

	src, err := header.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return err
	}

	dst, err := os.Create(filepath.Join(uploadDir, header.Filename))
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}

	return c.String(http.StatusOK, "File uploaded successfully")
}
