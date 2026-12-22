package updates

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendStatsPostsTheBatchAsItIs(t *testing.T) {
	var sent []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		sent, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	require.NoError(t, sendStats(server.URL, []byte(`{"schema":1}`)))
	assert.Equal(t, `{"schema":1}`, string(sent))
}

func statsErrorFor(t *testing.T, handler http.HandlerFunc) *StatsError {
	t.Helper()

	server := httptest.NewServer(handler)
	defer server.Close()

	var statsErr *StatsError
	require.True(t, errors.As(sendStats(server.URL, []byte("{}")), &statsErr))

	return statsErr
}

func TestSendStatsSaysWhetherToTryAgain(t *testing.T) {
	for status, retry := range map[int]bool{
		http.StatusOK:                    false,
		http.StatusCreated:               false,
		http.StatusBadRequest:            false,
		http.StatusRequestEntityTooLarge: false,
		http.StatusInternalServerError:   true,
		http.StatusInsufficientStorage:   true,
	} {
		err := statsErrorFor(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) })
		assert.Equal(t, status, err.Status)
		assert.Equal(t, retry, err.Retry, "status %d", status)
	}
}

func TestSendStatsReadsHowLongA429SaysToWait(t *testing.T) {
	err := statsErrorFor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "90")
		w.WriteHeader(http.StatusTooManyRequests)
	})

	assert.True(t, err.Retry)
	assert.Equal(t, 90*time.Second, err.RetryAfter)
}

func TestSendStatsToAServerThatIsNotThereIsTriedAgain(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	var statsErr *StatsError
	require.True(t, errors.As(sendStats(server.URL, []byte("{}")), &statsErr))
	assert.True(t, statsErr.Retry)
	assert.Zero(t, statsErr.Status)
}
