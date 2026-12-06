package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeClock is a clock a test moves.
type fakeClock struct{ at time.Time }

func (c *fakeClock) now() time.Time          { return c.at }
func (c *fakeClock) advance(d time.Duration) { c.at = c.at.Add(d) }

// limitedServer returns a server over a new directory, counting its limits by the clock.
func limitedServer(t *testing.T, clock *fakeClock) http.Handler {
	t.Helper()

	server, err := newServerAt(t.TempDir(), testPassword, clock.now)
	require.NoError(t, err)

	return server
}

// sendFrom sends feedback as the sender, whom a proxy in front of the server names.
func sendFrom(t *testing.T, handler http.Handler, sender, body string) (int, http.Header) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/feedback", strings.NewReader(body))
	req.Header.Set("X-Forwarded-For", sender)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	return recorder.Code, recorder.Result().Header
}

// One sender that posts a thousand times fills no more than its share of the box, and
// another sender is not affected.
func TestOneSenderCannotFillTheFeedbackBox(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	server := limitedServer(t, clock)

	accepted := 0
	for range 1000 {
		if status, _ := sendFrom(t, server, "203.0.113.7", `{"text": "spam"}`); status == http.StatusCreated {
			accepted++
		}
	}
	assert.Equal(t, defaultLimits.feedbackPerWindow, accepted)
	assert.Len(t, listed(t, server, "").Entries, defaultLimits.feedbackPerWindow)

	status, _ := sendFrom(t, server, "203.0.113.8", `{"text": "a real wish"}`)
	assert.Equal(t, http.StatusCreated, status, "another sender is not affected")
}

// A sender is told how long to wait, and may post again when that is over.
func TestRefusedSenderIsToldHowLongToWait(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	server := limitedServer(t, clock)

	for range defaultLimits.feedbackPerWindow {
		status, _ := sendFrom(t, server, "203.0.113.7", `{"text": "one"}`)
		require.Equal(t, http.StatusCreated, status)
		clock.advance(time.Minute)
	}

	// The oldest of the five is five minutes old.
	status, header := sendFrom(t, server, "203.0.113.7", `{"text": "one more"}`)
	assert.Equal(t, http.StatusTooManyRequests, status)

	wait, err := strconv.Atoi(header.Get("Retry-After"))
	require.NoError(t, err)
	assert.Equal(t, int((defaultLimits.feedbackWindow-5*time.Minute)/time.Second), wait)

	clock.advance(time.Duration(wait) * time.Second)
	status, _ = sendFrom(t, server, "203.0.113.7", `{"text": "one more"}`)
	assert.Equal(t, http.StatusCreated, status)
}

// A sender that writes a longer X-Forwarded-For than the proxy does is told apart by the
// entry the proxy added, and not by those the sender made up.
func TestSenderCannotMakeUpItsAddress(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	server := limitedServer(t, clock)

	accepted := 0
	for i := range 20 {
		sender := "198.51.100." + strconv.Itoa(i) + ", 203.0.113.7"
		if status, _ := sendFrom(t, server, sender, `{"text": "spam"}`); status == http.StatusCreated {
			accepted++
		}
	}

	assert.Equal(t, defaultLimits.feedbackPerWindow, accepted)
}

// A sender that fails to log in too often is refused, even with the right password, until
// its window is over. The same goes for the admin routes.
func TestFailedLoginsAreLimited(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	server := limitedServer(t, clock)

	login := func(sender, password, path string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.SetBasicAuth("", password)
		req.Header.Set("X-Forwarded-For", sender)

		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, req)

		return recorder.Code
	}

	for range defaultLimits.loginFailuresPerWindow {
		require.Equal(t, http.StatusUnauthorized, login("203.0.113.7", "wrong", "/admin/feedback"))
	}

	assert.Equal(t, http.StatusTooManyRequests, login("203.0.113.7", "wrong", "/admin/feedback"))
	assert.Equal(t, http.StatusTooManyRequests, login("203.0.113.7", testPassword, "/admin/feedback"))
	assert.Equal(t, http.StatusOK, login("203.0.113.8", testPassword, "/admin/feedback"), "another sender is not affected")

	clock.advance(defaultLimits.loginWindow)
	assert.Equal(t, http.StatusOK, login("203.0.113.7", testPassword, "/admin/feedback"))
}

func TestRateLimiterForgetsSendersPastTheirWindow(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	limiter := newRateLimiter(1, time.Minute, clock.now)

	for i := range maxSenders {
		assert.Zero(t, limiter.take("sender-"+strconv.Itoa(i)))
	}

	clock.advance(time.Minute)
	assert.Zero(t, limiter.take("late"))
	assert.Len(t, limiter.hits, 1, "the senders whose window was over are dropped")
}
