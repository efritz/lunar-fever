package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// proxiedRequest is a post that came from remote with the header a proxy chain built.
func proxiedRequest(remote, forwarded string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/feedback", nil)
	req.RemoteAddr = remote + ":4321"
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}

	return req
}

// Which entry of X-Forwarded-For is the sender depends on how many proxies append to it, and
// an entry the sender wrote ahead of those is never the sender.
func TestSenderOfByProxyHops(t *testing.T) {
	for _, tc := range []struct {
		name      string
		hops      int
		forwarded string
		expected  string
	}{
		{"no proxy ignores the header", 0, "198.51.100.1", "10.0.0.9"},
		{"no proxy ignores a spoofed header", 0, "1.2.3.4, 198.51.100.1", "10.0.0.9"},
		{"no header is the connection", 1, "", "10.0.0.9"},
		{"one hop takes the last entry", 1, "198.51.100.1", "198.51.100.1"},
		{"one hop and a spoofed prefix", 1, "6.6.6.6, 198.51.100.1", "198.51.100.1"},
		{"one hop and a long spoofed prefix", 1, "1.1.1.1, 2.2.2.2, 198.51.100.1", "198.51.100.1"},
		{"two hops take the one before the last", 2, "198.51.100.1, 203.0.113.50", "198.51.100.1"},
		{"two hops and a spoofed prefix", 2, "6.6.6.6, 198.51.100.1, 203.0.113.50", "198.51.100.1"},
		{"two hops and a header the proxies did not write", 2, "198.51.100.1", "10.0.0.9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, senderOf(proxiedRequest("10.0.0.9", tc.forwarded), tc.hops))
		})
	}
}

// A sender that prefixes the header with a new address for each post is still one sender,
// whatever the number of proxies, and the limit holds.
func TestSpoofedPrefixDoesNotEscapeTheLimit(t *testing.T) {
	for hops := 1; hops <= 2; hops++ {
		clock := &fakeClock{at: time.Unix(1_000_000, 0)}
		lim := defaultLimits
		lim.trustedProxyHops = hops

		server, err := newServerWith(t.TempDir(), testPassword, clock.now, lim)
		require.NoError(t, err)

		accepted := 0
		for i := range 50 {
			forwarded := "9.9.9." + strconv.Itoa(i) + ", 198.51.100.1"
			if hops == 2 {
				forwarded += ", 203.0.113.50"
			}

			if status, _ := sendFrom(t, server, forwarded, `{"text": "spam"}`); status == http.StatusCreated {
				accepted++
			}
		}
		assert.Equal(t, lim.feedbackPerWindow, accepted, "%d hops", hops)
	}
}

func TestLimitsFromEnv(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}

	got, err := limitsFromEnv(env(nil))
	require.NoError(t, err)
	assert.Equal(t, defaultLimits, got)

	got, err = limitsFromEnv(env(map[string]string{
		feedbackLimitEnvVar:  "2",
		feedbackWindowEnvVar: "30m",
		loginLimitEnvVar:     "3",
		loginWindowEnvVar:    "1h",
		proxyHopsEnvVar:      "0",
		statsLimitEnvVar:     "7",
		statsWindowEnvVar:    "2h",
		statsDayBytesEnvVar:  "1024",
		statsRetentionEnvVar: "48h",
	}))
	require.NoError(t, err)
	assert.Equal(t, limits{
		feedbackPerWindow:      2,
		feedbackWindow:         30 * time.Minute,
		statsPerWindow:         7,
		statsWindow:            2 * time.Hour,
		statsMaxDayBytes:       1024,
		statsRetention:         48 * time.Hour,
		loginFailuresPerWindow: 3,
		loginWindow:            time.Hour,
		trustedProxyHops:       0,
	}, got)

	for name, value := range map[string]string{
		feedbackLimitEnvVar:  "0",
		loginLimitEnvVar:     "many",
		proxyHopsEnvVar:      "-1",
		feedbackWindowEnvVar: "5",
		loginWindowEnvVar:    "-1m",
		statsLimitEnvVar:     "0",
		statsDayBytesEnvVar:  "a lot",
		statsRetentionEnvVar: "30d",
	} {
		_, err := limitsFromEnv(env(map[string]string{name: value}))
		assert.ErrorContains(t, err, name)
	}
}

// A limit set by the environment is the one a sender is held to.
func TestConfiguredFeedbackLimit(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	lim := defaultLimits
	lim.feedbackPerWindow = 2
	lim.feedbackWindow = 10 * time.Minute

	server, err := newServerWith(t.TempDir(), testPassword, clock.now, lim)
	require.NoError(t, err)

	for range 2 {
		status, _ := sendFrom(t, server, "203.0.113.7", `{"text": "a"}`)
		assert.Equal(t, http.StatusCreated, status)
	}
	status, _ := sendFrom(t, server, "203.0.113.7", `{"text": "a"}`)
	assert.Equal(t, http.StatusTooManyRequests, status)

	clock.advance(10 * time.Minute)
	status, _ = sendFrom(t, server, "203.0.113.7", `{"text": "a"}`)
	assert.Equal(t, http.StatusCreated, status)
}
