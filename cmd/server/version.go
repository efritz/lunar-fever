package main

import (
	"net/http"
	"os"
	"runtime/debug"

	"github.com/labstack/echo/v5"
)

// commitEnvVar is set by Render to the commit that it built, which is what the running server is.
const commitEnvVar = "RENDER_GIT_COMMIT"

// commit says which commit the running server was built from: what the host says it built, or
// else what the Go toolchain stamped into the binary, or "unknown".
func commit() string {
	if value := os.Getenv(commitEnvVar); value != "" {
		return value
	}

	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && setting.Value != "" {
				return setting.Value
			}
		}
	}

	return "unknown"
}

// version answers with the commit that the server is running, so that what is deployed can be
// told from what was pushed. It holds nothing that is secret.
func version() echo.HandlerFunc {
	return func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"commit": commit()})
	}
}
