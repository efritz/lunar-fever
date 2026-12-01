package updates

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendFeedback(t *testing.T) {
	var sent map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	require.NoError(t, sendFeedback(server.URL, "the doors are slow"))

	// The text, what the binary is, and nothing else
	assert.Equal(t, map[string]string{
		"text":    "the doors are slow",
		"version": version,
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
	}, sent)
}

// Feedback the server did not keep is not reported as sent.
func TestSendFeedbackThatIsNotKept(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusBadRequest, http.StatusInsufficientStorage, http.StatusInternalServerError} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
		}))

		assert.Error(t, sendFeedback(server.URL, "text"), "status %d", status)
		server.Close()
	}

	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	assert.Error(t, sendFeedback(server.URL, "text"), "a server that is not there")
}
