package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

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
	server := newServer(t.TempDir(), testPassword)

	status, body := get(t, server, "/")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "There is no release to download yet.")
	assert.NotContains(t, body, "Download for")
}

func TestIndexLinksTheReleaseOfEachPlatform(t *testing.T) {
	server := newServer(t.TempDir(), testPassword)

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
	server := newServer(t.TempDir(), testPassword)
	require.Equal(t, http.StatusOK, uploadFile(t, server, testPassword, "manifest.json",
		`{"files": ["lunar-fever-darwin-arm64_1", "lunar-fever-darwin-arm64_1.sum256"]}`))

	_, body := get(t, server, "/")
	assert.Contains(t, body, "Download for macOS (Apple Silicon)")
	assert.NotContains(t, body, "Windows")
}

func TestUploadRequiresThePassword(t *testing.T) {
	server := newServer(t.TempDir(), testPassword)

	assert.Equal(t, http.StatusUnauthorized, uploadFile(t, server, "wrong", "manifest.json", "{}"))

	status, _ := get(t, server, "/assets/manifest.json")
	assert.Equal(t, http.StatusNotFound, status)
}
