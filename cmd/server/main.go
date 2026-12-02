// Command server is the release server behind www.lunarfever.com. It takes the files that
// scripts/release.sh uploads, serves them under /assets, where a running game looks for an
// update, and links the current release of each platform from its front page. It also takes
// the feedback a player sends from the game, and lets whoever has the password read it.
package main

import (
	"crypto/subtle"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	// uploadDir is where the persistent disk is mounted (render.yaml).
	uploadDir = "/var/data"
	address   = ":8080"
)

// passwordEnvVar names the environment variable that holds the password asked of an upload.
const passwordEnvVar = "AUTH_PASSWORD"

func main() {
	if err := run(os.Getenv(passwordEnvVar)); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves until the server stops, which is always an error.
func run(authPassword string) error {
	server, err := newServer(uploadDir, authPassword)
	if err != nil {
		return err
	}

	return server.Start(address)
}

// errNoPassword is why a server without a password is not made.
var errNoPassword = errors.New(passwordEnvVar + " is not set or is empty: the server will not start without a password, since it would then take an upload from anyone")

// newServer returns a server that keeps its files in dir and asks authPassword of an upload.
// There is no server without a password: an empty one would match the empty password of a
// request that gives none, and anyone could replace the release that every game updates to.
func newServer(dir, authPassword string) (*echo.Echo, error) {
	if authPassword == "" {
		return nil, errNoPassword
	}

	// Any user name is accepted: the password alone guards uploads.
	auth := middleware.BasicAuth(func(_ *echo.Context, _, password string) (bool, error) {
		return subtle.ConstantTimeCompare([]byte(password), []byte(authPassword)) == 1, nil
	})

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())

	e.GET("/", index(dir))
	e.POST("/upload", upload(dir), auth)
	e.StaticFS("/assets", publicFS{os.DirFS(dir)})

	// Anyone may send feedback, and only someone with the password may read it or change it.
	feedback := newFeedbackStore(dir)
	e.POST("/feedback", sendFeedback(feedback), middleware.BodyLimit(maxFeedbackBody))

	admin := e.Group("/admin", auth)
	admin.GET("/feedback", listFeedback(feedback))
	admin.DELETE("/feedback", clearFeedback(feedback))
	admin.POST("/feedback/consolidate", consolidateFeedback(feedback))
	admin.PATCH("/feedback/:id", editFeedback(feedback))
	admin.DELETE("/feedback/:id", removeFeedback(feedback))

	return e, nil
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

		// Each upload is a chance to drop the releases that are past keeping: the disk is
		// small beside a release. The file is saved either way, so a prune that fails is
		// logged and does not fail the upload.
		removed, err := pruneReleases(dir, time.Now())
		if err != nil {
			slog.Warn("pruning old releases", "error", err)
		}
		if len(removed) > 0 {
			slog.Info("pruned old releases", "files", removed)
		}

		return c.String(http.StatusOK, "File uploaded successfully")
	}
}
