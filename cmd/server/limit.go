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
	// feedbackPerWindow is how many posts of feedback one sender may make in feedbackWindow.
	// A player has little to say in an hour, and a sender that says more is filling the box
	// that everyone shares.
	feedbackPerWindow = 5
	feedbackWindow    = time.Hour

	// loginFailuresPerWindow is how many failed logins one sender may make in loginWindow
	// before it is refused, whatever password it tries next.
	loginFailuresPerWindow = 10
	loginWindow            = 15 * time.Minute

	// trustedProxyHops is how many proxies in front of the server add to X-Forwarded-For.
	// The sender is the address the last of them saw, which is that many entries from the
	// end: the entries before it are written by the sender, who may make up any.
	trustedProxyHops = 1

	// maxSenders is how many senders a limiter keeps a record of before it forgets those
	// whose window is over, so that a limiter cannot be made to fill the memory.
	maxSenders = 10000
)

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
// connect to it, or the address of the connection when there is no proxy.
func senderOf(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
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
func limitSenders(limiter *rateLimiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if wait := limiter.take(senderOf(c.Request())); wait > 0 {
				return tooManyRequests(c, wait)
			}

			return next(c)
		}
	}
}

// limitFailedLogins refuses a sender that has failed to log in too often, before its
// password is looked at, and counts each request that the password does not pass. A login
// that passes clears the count. It goes in front of the middleware that asks the password.
func limitFailedLogins(limiter *rateLimiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			sender := senderOf(c.Request())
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
