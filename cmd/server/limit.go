package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	// maxSenders is how many senders a limiter keeps a record of before it forgets those
	// whose window is over, so that a limiter cannot be made to fill the memory.
	maxSenders = 10000
)

// limits is what one sender is allowed, and which entries of X-Forwarded-For are believed.
type limits struct {
	// feedbackPerWindow is how many posts of feedback one sender may make in feedbackWindow.
	// A player has little to say in an hour, and a sender that says more is filling the box
	// that everyone shares.
	feedbackPerWindow int
	feedbackWindow    time.Duration

	// statsPerWindow is how many batches of play stats one sender may post in statsWindow. A
	// game posts about one a minute, and a restart or two posts more.
	statsPerWindow int
	statsWindow    time.Duration

	// statsMaxDayBytes is the most bytes the play stats of one day are let grow to, past which
	// a batch is refused until the next day, and statsRetention how long a day is kept.
	statsMaxDayBytes int
	statsRetention   time.Duration

	// loginFailuresPerWindow is how many failed logins one sender may make in loginWindow
	// before it is refused, whatever password it tries next.
	loginFailuresPerWindow int
	loginWindow            time.Duration

	// trustedProxyHops is how many proxies in front of the server add to X-Forwarded-For.
	// The sender is the address the last of them saw, which is that many entries from the
	// end: the entries before it are written by the sender, who may make up any. Zero is a
	// server that nothing is in front of, and whose senders are the connections.
	trustedProxyHops int
}

// defaultLimits are the limits of a server whose environment sets none.
var defaultLimits = limits{
	feedbackPerWindow:      5,
	feedbackWindow:         time.Hour,
	statsPerWindow:         120,
	statsWindow:            time.Hour,
	statsMaxDayBytes:       64 << 20,
	statsRetention:         720 * time.Hour,
	loginFailuresPerWindow: 10,
	loginWindow:            15 * time.Minute,
	trustedProxyHops:       1,
}

// The environment variables that set a limit. A window is a Go duration, such as 90m.
const (
	feedbackLimitEnvVar  = "FEEDBACK_LIMIT"
	feedbackWindowEnvVar = "FEEDBACK_WINDOW"
	statsLimitEnvVar     = "STATS_LIMIT"
	statsWindowEnvVar    = "STATS_WINDOW"
	statsDayBytesEnvVar  = "STATS_MAX_DAY_BYTES"
	statsRetentionEnvVar = "STATS_RETENTION"
	loginLimitEnvVar     = "LOGIN_FAILURE_LIMIT"
	loginWindowEnvVar    = "LOGIN_FAILURE_WINDOW"
	proxyHopsEnvVar      = "TRUSTED_PROXY_HOPS"
)

// limitsFromEnv reads the limits from getenv, which is os.Getenv. A variable that is unset
// or empty leaves the default, and one that is not a valid value is an error: a limit that
// is silently the default is a limit nobody knows the value of.
func limitsFromEnv(getenv func(string) string) (limits, error) {
	l := defaultLimits

	counts := []struct {
		name string
		into *int
		min  int
	}{
		{feedbackLimitEnvVar, &l.feedbackPerWindow, 1},
		{statsLimitEnvVar, &l.statsPerWindow, 1},
		{statsDayBytesEnvVar, &l.statsMaxDayBytes, 1},
		{loginLimitEnvVar, &l.loginFailuresPerWindow, 1},
		{proxyHopsEnvVar, &l.trustedProxyHops, 0},
	}
	for _, c := range counts {
		value := getenv(c.name)
		if value == "" {
			continue
		}

		n, err := strconv.Atoi(value)
		if err != nil || n < c.min {
			return limits{}, fmt.Errorf("%s=%q: want a whole number of at least %d", c.name, value, c.min)
		}
		*c.into = n
	}

	windows := []struct {
		name string
		into *time.Duration
	}{
		{feedbackWindowEnvVar, &l.feedbackWindow},
		{statsWindowEnvVar, &l.statsWindow},
		{statsRetentionEnvVar, &l.statsRetention},
		{loginWindowEnvVar, &l.loginWindow},
	}
	for _, w := range windows {
		value := getenv(w.name)
		if value == "" {
			continue
		}

		d, err := time.ParseDuration(value)
		if err != nil || d <= 0 {
			return limits{}, fmt.Errorf("%s=%q: want a positive duration such as 90m", w.name, value)
		}
		*w.into = d
	}

	return l, nil
}

// rateLimiter allows each sender a number of events in a window of time.
type rateLimiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu   sync.Mutex
	hits map[string][]time.Time
}

func newRateLimiter(max int, window time.Duration, now func() time.Time) *rateLimiter {
	return &rateLimiter{max: max, window: window, now: now, hits: map[string][]time.Time{}}
}

// recent returns the times of the sender's events that are still in the window, and keeps
// only them. The lock is held.
func (l *rateLimiter) recent(sender string, now time.Time) []time.Time {
	hits := l.hits[sender]
	for len(hits) > 0 && now.Sub(hits[0]) >= l.window {
		hits = hits[1:]
	}

	if len(hits) == 0 {
		delete(l.hits, sender)
		return nil
	}

	l.hits[sender] = hits
	return hits
}

// wait returns how long the sender must wait before it may make an event, which is nothing
// when it may now. It records nothing.
func (l *rateLimiter) wait(sender string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	hits := l.recent(sender, now)
	if len(hits) < l.max {
		return 0
	}

	return hits[len(hits)-l.max].Add(l.window).Sub(now)
}

// record notes an event of the sender.
func (l *rateLimiter) record(sender string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if len(l.hits) >= maxSenders {
		for other := range l.hits {
			l.recent(other, now)
		}
	}

	l.hits[sender] = append(l.recent(sender, now), now)
}

// take records an event of the sender if it may make one, and returns how long it has to
// wait if it may not.
func (l *rateLimiter) take(sender string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	hits := l.recent(sender, now)
	if len(hits) >= l.max {
		return hits[len(hits)-l.max].Add(l.window).Sub(now)
	}

	if len(l.hits) >= maxSenders {
		for other := range l.hits {
			l.recent(other, now)
		}
	}

	l.hits[sender] = append(hits, now)
	return 0
}

// forget drops what the limiter holds of the sender.
func (l *rateLimiter) forget(sender string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.hits, sender)
}

// senderOf returns who a request is from: the address the proxy in front of the server saw
// connect to it, or the address of the connection when there is no proxy. A header with
// fewer entries than there are proxies was not written by them, and is not believed.
func senderOf(r *http.Request, trustedProxyHops int) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" && trustedProxyHops > 0 {
		addresses := strings.Split(forwarded, ",")
		if len(addresses) >= trustedProxyHops {
			return strings.TrimSpace(addresses[len(addresses)-trustedProxyHops])
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

// tooManyRequests answers a sender that has to wait, and says for how long.
func tooManyRequests(c *echo.Context, wait time.Duration) error {
	seconds := int(wait.Round(time.Second) / time.Second)
	if seconds < 1 {
		seconds = 1
	}

	c.Response().Header().Set("Retry-After", strconv.Itoa(seconds))

	return echo.NewHTTPError(http.StatusTooManyRequests, fmt.Sprintf("too many requests: try again in %d seconds", seconds))
}

// limitSenders refuses a sender that has made too many requests to a route, counting each.
func limitSenders(limiter *rateLimiter, hops int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if wait := limiter.take(senderOf(c.Request(), hops)); wait > 0 {
				return tooManyRequests(c, wait)
			}

			return next(c)
		}
	}
}

// limitFailedLogins refuses a sender that has failed to log in too often, before its
// password is looked at, and counts each request that the password does not pass. A login
// that passes clears the count. It goes in front of the middleware that asks the password.
func limitFailedLogins(limiter *rateLimiter, hops int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			sender := senderOf(c.Request(), hops)
			if wait := limiter.wait(sender); wait > 0 {
				return tooManyRequests(c, wait)
			}

			err := next(c)

			var status interface{ StatusCode() int }
			if errors.As(err, &status) && status.StatusCode() == http.StatusUnauthorized {
				limiter.record(sender)
			} else if err == nil {
				limiter.forget(sender)
			}

			return err
		}
	}
}
