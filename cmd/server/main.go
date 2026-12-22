// Command server is the release server behind www.lunarfever.com. It takes the files that
// scripts/release.sh uploads, serves them under /assets, where a running game looks for an
// update, and links the current release of each platform from its front page. It also takes
// the feedback a player sends from the game and the play stats a game that shares them sends,
// and lets whoever has the password read them.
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
	if err := run(os.Getenv(passwordEnvVar), os.Getenv); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves until the server stops, which is always an error.
func run(authPassword string, getenv func(string) string) error {
	limits, err := limitsFromEnv(getenv)
	if err != nil {
		return err
	}

	server, err := newServerWith(uploadDir, authPassword, time.Now, limits)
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
	return newServerAt(dir, authPassword, time.Now)
}

// newServerAt is newServer with the clock that the limits of a sender are counted by.
func newServerAt(dir, authPassword string, now func() time.Time) (*echo.Echo, error) {
	return newServerWith(dir, authPassword, now, defaultLimits)
}

// newServerWith is newServerAt with the limits a sender is held to.
func newServerWith(dir, authPassword string, now func() time.Time, lim limits) (*echo.Echo, error) {
	if authPassword == "" {
		return nil, errNoPassword
	}

	// Any user name is accepted: the password alone guards uploads.
	auth := middleware.BasicAuth(func(_ *echo.Context, _, password string) (bool, error) {
		return subtle.ConstantTimeCompare([]byte(password), []byte(authPassword)) == 1, nil
	})

	// A sender that fails to log in too often is refused before its password is looked at.
	logins := limitFailedLogins(newRateLimiter(lim.loginFailuresPerWindow, lim.loginWindow, now), lim.trustedProxyHops)

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())

	e.GET("/", index(dir))
	e.GET("/version", version())
	e.POST("/upload", upload(dir), logins, auth)
	e.StaticFS("/assets", publicFS{os.DirFS(dir)})

	// Anyone may send feedback, and only someone with the password may read it or change it.
	feedback := newFeedbackStore(dir)
	// One sender may not fill the box that everyone shares.
	feedbackLimit := limitSenders(newRateLimiter(lim.feedbackPerWindow, lim.feedbackWindow, now), lim.trustedProxyHops)
	e.POST("/feedback", sendFeedback(feedback), feedbackLimit, middleware.BodyLimit(maxFeedbackBody))

	// Anyone may send play stats, and only someone with the password may read them.
	stats := newStatsStore(dir, now, lim)
	statsLimit := limitSenders(newRateLimiter(lim.statsPerWindow, lim.statsWindow, now), lim.trustedProxyHops)
	e.POST("/stats", sendStats(stats), statsLimit, middleware.BodyLimit(maxStatsBody))

	admin := e.Group("/admin", logins, auth)
	admin.GET("/feedback", listFeedback(feedback))
	admin.DELETE("/feedback", clearFeedback(feedback))
	admin.POST("/feedback/consolidate", consolidateFeedback(feedback))
	admin.PATCH("/feedback/:id", editFeedback(feedback))
	admin.DELETE("/feedback/:id", removeFeedback(feedback))
	admin.GET("/stats", listStats(stats))
	admin.GET("/stats/:date", getStats(stats))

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

		if err := saveUpload(dir, header.Filename, src, time.Now()); err != nil {
			return err
		}

		return c.String(http.StatusOK, "File uploaded successfully")
	}
}

// saveUpload keeps what src holds as the file name in dir. Releases past keeping are removed
// first, since a disk that is full of them takes nothing else, and again after, since the
// upload may be the manifest that makes the previous release past keeping. A prune that
// fails is logged and does not fail the upload.
//
// The file is written beside its name and renamed into place, so an upload that fails
// halfway, on a full disk or a lost connection, leaves the file that was there and not a
// truncated one: a half manifest would break the front page and every game's update check.
func saveUpload(dir, name string, src io.Reader, now time.Time) error {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	prune(dir, now)

	temp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())

	if _, err := io.Copy(temp, src); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temp.Name(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(temp.Name(), filepath.Join(dir, name)); err != nil {
		return err
	}

	prune(dir, now)

	return nil
}

// prune removes the releases that are past keeping, and logs what it did.
func prune(dir string, now time.Time) {
	removed, err := pruneReleases(dir, now)
	if err != nil {
		slog.Warn("pruning old releases", "error", err)
	}
	if len(removed) > 0 {
		slog.Info("pruned old releases", "files", removed)
	}
}
