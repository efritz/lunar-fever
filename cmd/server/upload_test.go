package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failingReader gives some of a file and then fails, as a disk that fills or a connection
// that drops does halfway through an upload.
type failingReader struct{ sent bool }

func (r *failingReader) Read(p []byte) (int, error) {
	if r.sent {
		return 0, errors.New("disk full")
	}

	r.sent = true
	return copy(p, "{\"files\": [\"lunar"), nil
}

// An upload that fails halfway leaves the file that was there, leaves nothing beside it, and
// has already removed what was past keeping to make room.
func TestUploadThatFailsLeavesTheFileThatWasThere(t *testing.T) {
	dir := t.TempDir()
	manifest := `{"files": ["lunar-fever-darwin-arm64_2", "lunar-fever-darwin-arm64_2.sum256"]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644))
	for _, name := range []string{"lunar-fever-darwin-arm64_1", "lunar-fever-darwin-arm64_2"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644))
	}
	age(t, dir, "lunar-fever-darwin-arm64_1", 8*24*time.Hour)

	require.Error(t, saveUpload(dir, "manifest.json", &failingReader{}, time.Now()))

	content, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	require.NoError(t, err)
	assert.Equal(t, manifest, string(content))
	assert.NoFileExists(t, filepath.Join(dir, "lunar-fever-darwin-arm64_1"), "pruned before the write")

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 2, "the manifest and the current release, and no temporary file")

	status, _ := get(t, newTestServer(t, dir), "/")
	assert.Equal(t, http.StatusOK, status)
}
