package updates

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The sha256 of "hello world".
const helloChecksum = "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"

func TestChecksumFromReader(t *testing.T) {
	for _, tc := range []struct {
		name, content, expected string
	}{
		{"empty", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"hello world", "hello world", helloChecksum},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checksum, err := checksumFromReader(strings.NewReader(tc.content))
			require.NoError(t, err)
			assert.Equal(t, tc.expected, checksum)
		})
	}
}

func TestChecksumFromPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0644))

	checksum, err := checksumFromPath(path)
	require.NoError(t, err)
	assert.Equal(t, helloChecksum, checksum)

	_, err = checksumFromPath(filepath.Join(t.TempDir(), "missing"))
	assert.Error(t, err)
}

// releaseServer serves the given files as the release server does its assets.
func releaseServer(t *testing.T, files map[string]string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.Error(w, "This service has been suspended.", http.StatusServiceUnavailable)
			return
		}

		_, _ = w.Write([]byte(content))
	}))
	t.Cleanup(server.Close)

	return server.URL + "/"
}

func TestNewUpdater(t *testing.T) {
	binary := "lunar-fever-" + runtime.GOOS + "-" + runtime.GOARCH + "_20260101_000000"

	// The manifest lists another platform first, so the platform's files are not the first two.
	baseURL := releaseServer(t, map[string]string{
		"manifest.json":    `{"version": "v0.1.2", "files": ["lunar-fever-other-os_1", "lunar-fever-other-os_1.sum256", "` + binary + `.sum256", "` + binary + `"]}`,
		binary:             "hello world",
		binary + ".sum256": helloChecksum + "\n",
	})

	updater, err := newUpdater(baseURL)
	require.NoError(t, err)
	assert.Equal(t, binary, updater.binaryBasename)
	assert.Equal(t, helloChecksum, updater.updateChecksum)

	// A test binary is not a release and is linked without a version.
	current, update := updater.Versions()
	assert.Equal(t, "dev", current)
	assert.Equal(t, "v0.1.2", update)

	hasUpdate, err := updater.HasUpdate()
	require.NoError(t, err)
	assert.True(t, hasUpdate)

	contents, err := updater.getBinary()
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(contents))
}

func TestNewUpdaterWithoutReleaseForPlatform(t *testing.T) {
	baseURL := releaseServer(t, map[string]string{
		"manifest.json": `{"files": ["lunar-fever-other-os_1", "lunar-fever-other-os_1.sum256"]}`,
	})

	updater, err := newUpdater(baseURL)
	require.NoError(t, err)

	hasUpdate, err := updater.HasUpdate()
	require.NoError(t, err)
	assert.False(t, hasUpdate)
}

func TestNewUpdaterServerError(t *testing.T) {
	// A server that answers with an error page has no manifest to read.
	_, err := newUpdater(releaseServer(t, nil))
	assert.ErrorContains(t, err, "503")
}

func TestGetBinaryMismatchedChecksum(t *testing.T) {
	baseURL := releaseServer(t, map[string]string{"binary": "tampered"})

	_, err := (&Updater{baseURL: baseURL, binaryBasename: "binary", updateChecksum: helloChecksum}).getBinary()
	assert.Error(t, err)
}

func TestHasUpdate(t *testing.T) {
	// HasUpdate compares against the running binary, which is this test binary
	path, err := os.Executable()
	require.NoError(t, err)
	self, err := checksumFromPath(path)
	require.NoError(t, err)

	hasUpdate, err := (&Updater{updateChecksum: self}).HasUpdate()
	require.NoError(t, err)
	assert.False(t, hasUpdate, "the binary is already the update")

	hasUpdate, err = (&Updater{updateChecksum: helloChecksum}).HasUpdate()
	require.NoError(t, err)
	assert.True(t, hasUpdate)
}
