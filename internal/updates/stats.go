package updates

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

// statsURL is where the release server takes a game's play stats (cmd/server).
const statsURL = "https://www.lunarfever.com/stats"

// StatsURLEnvVar names another place to send play stats, such as a server run locally with
// go run ./cmd/server. It is for the owner and for tests: a player's game has it unset.
const StatsURLEnvVar = "LUNAR_FEVER_STATS_URL"

// StatsError is why the server did not take a batch of play stats. Retry says whether the
// same batch may be sent again later: the network failed, or the server answered 5xx or 429.
// A 4xx other than 429 is the batch or the game refused, and sending it again would be
// refused again. RetryAfter is how long a 429 said to wait, and zero when it said nothing.
type StatsError struct {
	Status     int
	Retry      bool
	RetryAfter time.Duration
	Err        error
}

func (e *StatsError) Error() string {
	return e.Err.Error()
}

func (e *StatsError) Unwrap() error {
	return e.Err
}

// Version returns what this binary was built as: a release such as v0.1.2, or a development
// build's name.
func Version() string {
	return version
}

// SendStats posts a batch of play stats, which the game has already written as JSON, to the
// release server, or to LUNAR_FEVER_STATS_URL when it is set. It gives up after as long as
// the update check does, and returns nil only when the server answered 202; any other answer
// is a *StatsError. It waits on the network, so the game calls it from a goroutine of its own.
func SendStats(batch []byte) error {
	url := statsURL
	if override := os.Getenv(StatsURLEnvVar); override != "" {
		url = override
	}

	return sendStats(url, batch)
}

func sendStats(url string, batch []byte) error {
	client := http.Client{Timeout: checkTimeout}

	resp, err := client.Post(url, "application/json", bytes.NewReader(batch))
	if err != nil {
		return &StatsError{Retry: true, Err: err}
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusAccepted:
		return nil

	case http.StatusTooManyRequests:
		return &StatsError{
			Status:     resp.StatusCode,
			Retry:      true,
			RetryAfter: retryAfter(resp.Header.Get("Retry-After")),
			Err:        errors.New("the server asked to wait"),
		}

	default:
		return &StatsError{
			Status: resp.StatusCode,
			Retry:  resp.StatusCode >= 500,
			Err:    fmt.Errorf("the server answered %s", resp.Status),
		}
	}
}

// retryAfter reads a Retry-After of whole seconds, which is how the server writes it, and is
// zero for anything else.
func retryAfter(header string) time.Duration {
	seconds, err := strconv.Atoi(header)
	if err != nil || seconds < 0 {
		return 0
	}

	return time.Duration(seconds) * time.Second
}
