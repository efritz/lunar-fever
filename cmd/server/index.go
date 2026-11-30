package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v5"
)

//go:embed index.html
var indexHTML string

// download is the release of one platform, as the front page offers it.
type download struct {
	Platform string
	File     string

	// MacOS says the file is a bare macOS binary, which a browser saves without the right to
	// run it and marks as quarantined, so the page says how to start it.
	MacOS bool
}

// index returns the front page: a link to the current release of each platform, read from
// the manifest in dir each time, so that it follows the release without a deploy.
func index(dir string) echo.HandlerFunc {
	page := template.Must(template.New("index").Parse(indexHTML))

	return func(c *echo.Context) error {
		downloads, err := currentDownloads(dir)
		if err != nil {
			return err
		}

		var buf bytes.Buffer
		if err := page.Execute(&buf, downloads); err != nil {
			return err
		}

		return c.HTMLBlob(http.StatusOK, buf.Bytes())
	}
}

// currentDownloads returns the binary that the manifest in dir lists for each platform a
// release is built for. There are none before the first release.
//
// A release file is named lunar-fever-<os>-<arch>_<timestamp>, with .exe on Windows, and
// has a checksum beside it named the same with .sum256 (scripts/release-build.sh). The game
// finds its update by the same prefix (internal/game/client/updates).
func currentDownloads(dir string) ([]download, error) {
	content, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	manifest := struct{ Files []string }{}
	if err := json.Unmarshal(content, &manifest); err != nil {
		return nil, err
	}

	var downloads []download
	for _, platform := range []struct {
		prefix string
		name   string
		macOS  bool
	}{
		{"lunar-fever-darwin-arm64_", "macOS (Apple Silicon)", true},
		{"lunar-fever-windows-amd64_", "Windows", false},
	} {
		for _, file := range manifest.Files {
			if strings.HasPrefix(file, platform.prefix) && !strings.HasSuffix(file, ".sum256") {
				downloads = append(downloads, download{Platform: platform.name, File: file, MacOS: platform.macOS})
				break
			}
		}
	}

	return downloads, nil
}
