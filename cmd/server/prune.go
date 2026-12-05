package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// manifestFile lists the files of the current release (docs/explanation/releases.md).
	manifestFile = "manifest.json"

	// releasePrefix begins the name of every file of a release, and of nothing else the
	// server keeps.
	releasePrefix = "lunar-fever-"

	// releaseRetention is how long after its upload a release file is kept when the
	// manifest does not list it.
	releaseRetention = 7 * 24 * time.Hour
)

// readManifest returns the files that the manifest in dir lists, which are none before the
// first release.
func readManifest(dir string) ([]string, error) {
	content, err := os.ReadFile(filepath.Join(dir, manifestFile))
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

	return manifest.Files, nil
}

// pruneReleases removes the release files in dir that the manifest does not list and that
// were uploaded more than releaseRetention before now, and returns their names. The files
// of the current release are kept however old they are, and so is everything that is not a
// release file: the manifest and the feedback.
//
// Nothing is removed when the manifest cannot be read or lists no file, since nothing then
// says which release is the current one. A release that is being uploaded is not in the
// manifest yet, which is uploaded last, and is kept because it is new.
func pruneReleases(dir string, now time.Time) ([]string, error) {
	current, err := readManifest(dir)
	if err != nil || len(current) == 0 {
		return nil, err
	}

	keep := map[string]struct{}{}
	for _, file := range current {
		keep[file] = struct{}{}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var removed []string
	var errs []error
	for _, entry := range entries {
		name := entry.Name()
		if _, ok := keep[name]; ok || !entry.Type().IsRegular() || !strings.HasPrefix(name, releasePrefix) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if now.Sub(info.ModTime()) <= releaseRetention {
			continue
		}

		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			errs = append(errs, err)
			continue
		}

		removed = append(removed, name)
	}

	return removed, errors.Join(errs...)
}
