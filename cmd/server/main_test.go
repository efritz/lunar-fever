package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testPassword = "secret"

// request returns the status and body the server gives a request.
func request(t *testing.T, handler http.Handler, req *http.Request) (int, string) {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	return recorder.Code, recorder.Body.String()
}

func get(t *testing.T, handler http.Handler, path string) (int, string) {
	t.Helper()

	return request(t, handler, httptest.NewRequest(http.MethodGet, path, nil))
}

// uploadFile uploads a file as scripts/release-upload.sh does, with the given password.
func uploadFile(t *testing.T, handler http.Handler, password, name, content string) int {
	t.Helper()

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	require.NoError(t, err)
	_, err = part.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, form.Close())

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.SetBasicAuth("", password)

	status, _ := request(t, handler, req)
	return status
}

func TestIndexWithoutRelease(t *testing.T) {
	server := newTestServer(t, t.TempDir())

	status, body := get(t, server, "/")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "There is no release to download yet.")
	assert.NotContains(t, body, "Download for")
}

func TestIndexLinksTheReleaseOfEachPlatform(t *testing.T) {
	server := newTestServer(t, t.TempDir())

	for name, content := range map[string]string{
		"lunar-fever-darwin-arm64_1":             "mac",
		"lunar-fever-darwin-arm64_1.sum256":      "mac checksum",
		"lunar-fever-windows-amd64_1.exe":        "windows",
		"lunar-fever-windows-amd64_1.exe.sum256": "windows checksum",
		"manifest.json": `{"files": ["lunar-fever-darwin-arm64_1", "lunar-fever-darwin-arm64_1.sum256",
			"lunar-fever-windows-amd64_1.exe", "lunar-fever-windows-amd64_1.exe.sum256"]}`,
	} {
		require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, name, content))
	}

	status, body := get(t, server, "/")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `<a class="download" href="/assets/lunar-fever-darwin-arm64_1" download>Download for macOS (Apple Silicon)</a>`)
	assert.Contains(t, body, `<a class="download" href="/assets/lunar-fever-windows-amd64_1.exe" download>Download for Windows</a>`)
	assert.NotContains(t, body, `sum256"`, "a checksum is not offered as a download")
	assert.Contains(t, body, "chmod +x lunar-fever-darwin-arm64_1\n")

	// What the page links is what the server serves.
	status, body = get(t, server, "/assets/lunar-fever-windows-amd64_1.exe")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "windows", body)
}

func TestIndexWithOnePlatformReleased(t *testing.T) {
	server := newTestServer(t, t.TempDir())
	require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "manifest.json",
		`{"files": ["lunar-fever-darwin-arm64_1", "lunar-fever-darwin-arm64_1.sum256"]}`))

	_, body := get(t, server, "/")
	assert.Contains(t, body, "Download for macOS (Apple Silicon)")
	assert.NotContains(t, body, "Windows")
}

// age makes the file in dir look as if it had been uploaded that long ago.
func age(t *testing.T, dir, name string, ago time.Duration) {
	t.Helper()

	then := time.Now().Add(-ago)
	require.NoError(t, os.Chtimes(filepath.Join(dir, name), then, then))
}

func TestUploadPrunesReleasesPastKeeping(t *testing.T) {
	dir := t.TempDir()
	server := newTestServer(t, dir)

	for _, name := range []string{
		"lunar-fever-darwin-arm64_1", "lunar-fever-darwin-arm64_1.sum256",
		"lunar-fever-darwin-arm64_2", "lunar-fever-darwin-arm64_2.sum256",
		"lunar-fever-darwin-arm64_3", "lunar-fever-darwin-arm64_3.sum256",
		"notes.txt",
	} {
		require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, name, name))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(dir, feedbackDir), os.ModePerm))
	require.NoError(t, os.WriteFile(filepath.Join(dir, feedbackDir, feedbackFile), []byte("[]"), 0644))

	// The first release is past keeping, the second is not, and the third is the current
	// one, which is kept however old it is.
	for name, ago := range map[string]time.Duration{
		"lunar-fever-darwin-arm64_1":        8 * 24 * time.Hour,
		"lunar-fever-darwin-arm64_1.sum256": 8 * 24 * time.Hour,
		"lunar-fever-darwin-arm64_2":        6 * 24 * time.Hour,
		"lunar-fever-darwin-arm64_2.sum256": 6 * 24 * time.Hour,
		"lunar-fever-darwin-arm64_3":        30 * 24 * time.Hour,
		"lunar-fever-darwin-arm64_3.sum256": 30 * 24 * time.Hour,
		"notes.txt":                         30 * 24 * time.Hour,
		feedbackDir:                         30 * 24 * time.Hour,
	} {
		age(t, dir, name, ago)
	}

	require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "manifest.json",
		`{"files": ["lunar-fever-darwin-arm64_3", "lunar-fever-darwin-arm64_3.sum256"]}`))

	assert.NoFileExists(t, filepath.Join(dir, "lunar-fever-darwin-arm64_1"))
	assert.NoFileExists(t, filepath.Join(dir, "lunar-fever-darwin-arm64_1.sum256"))
	for _, name := range []string{
		"lunar-fever-darwin-arm64_2", "lunar-fever-darwin-arm64_2.sum256",
		"lunar-fever-darwin-arm64_3", "lunar-fever-darwin-arm64_3.sum256",
		"notes.txt", "manifest.json", filepath.Join(feedbackDir, feedbackFile),
	} {
		assert.FileExists(t, filepath.Join(dir, name))
	}
}

// Without a manifest that lists a release, nothing says which files are the current one,
// and none is removed.
func TestUploadPrunesNothingWithoutACurrentRelease(t *testing.T) {
	for name, manifest := range map[string]string{
		"no manifest":       "",
		"an empty manifest": `{"files": []}`,
		"a broken manifest": `{"files": `,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			server := newTestServer(t, dir)

			require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "lunar-fever-darwin-arm64_1", "mac"))
			age(t, dir, "lunar-fever-darwin-arm64_1", 30*24*time.Hour)

			if manifest != "" {
				require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "manifest.json", manifest))
			}
			require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "lunar-fever-darwin-arm64_2", "mac"))

			assert.FileExists(t, filepath.Join(dir, "lunar-fever-darwin-arm64_1"))
		})
	}
}

func TestUploadRequiresThePassword(t *testing.T) {
	server := newTestServer(t, t.TempDir())

	assert.Equal(t, http.StatusUnauthorized, uploadFile(t, server, "wrong", "manifest.json", "{}"))

	status, _ := get(t, server, "/assets/manifest.json")
	assert.Equal(t, http.StatusNotFound, status)
}

// newTestServer returns a server over dir that asks testPassword of an upload. Its clock is a
// day on at each look, so that the limits of a sender never apply to a test that is not
// about them (limit_test.go).
func newTestServer(t *testing.T, dir string) http.Handler {
	t.Helper()

	var ticks atomic.Int64
	now := func() time.Time { return time.Unix(0, 0).Add(time.Duration(ticks.Add(1)) * 24 * time.Hour) }

	server, err := newServerAt(dir, testPassword, now)
	require.NoError(t, err)

	return server
}

func TestUploadWithNoPasswordIsRefused(t *testing.T) {
	server := newTestServer(t, t.TempDir())

	assert.Equal(t, http.StatusUnauthorized, uploadFile(t, server, "", "manifest.json", "{}"))

	status, _ := get(t, server, "/assets/manifest.json")
	assert.Equal(t, http.StatusNotFound, status)
}

// A server with an empty password would take the upload of a request that gives none, so
// there is no such server: it is not made, and the program stops before it listens.
func TestServerDoesNotStartWithoutAPassword(t *testing.T) {
	server, err := newServer(t.TempDir(), "")
	require.ErrorIs(t, err, errNoPassword)
	assert.Nil(t, server)
	assert.Contains(t, err.Error(), passwordEnvVar)

	assert.ErrorIs(t, run("", os.Getenv), errNoPassword)
}

// The program itself, run without the variable and with it empty, says why and exits 1.
func TestMainExitsWithoutAPassword(t *testing.T) {
	if os.Getenv("SERVER_TEST_RUN_MAIN") == "1" {
		main()
		return
	}

	for _, testCase := range []struct {
		name string
		env  []string
	}{
		{name: "unset"},
		{name: "empty", env: []string{passwordEnvVar + "="}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestMainExitsWithoutAPassword$")
			cmd.Env = append([]string{"SERVER_TEST_RUN_MAIN=1"}, testCase.env...)

			output, err := cmd.CombinedOutput()

			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "the program stopped by itself: %s", output)
			assert.Equal(t, 1, exit.ExitCode())
			assert.Contains(t, string(output), passwordEnvVar+" is not set or is empty")
		})
	}
}

// The server says which commit it is running, from what the host built.
func TestVersionSaysTheCommitThatIsRunning(t *testing.T) {
	t.Setenv(commitEnvVar, "9568f18108bb")

	server, err := newServer(t.TempDir(), testPassword)
	require.NoError(t, err)

	status, body := get(t, server, "/version")
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"commit":"9568f18108bb"}`, body)
}
