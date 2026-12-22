package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// statsSender is an address that a proxy in front of the server names as the sender.
const statsSender = "203.0.113.9"

// statsServer returns a server over dir, held to the limits, counting by the clock.
func statsServer(t *testing.T, dir string, clock *fakeClock, lim limits) http.Handler {
	t.Helper()

	server, err := newServerWith(dir, testPassword, clock.now, lim)
	require.NoError(t, err)

	return server
}

// sendStatsFrom posts a batch as the sender and returns the status, the header, and the body.
func sendStatsFrom(t *testing.T, handler http.Handler, sender, body string) (int, http.Header, string) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/stats", strings.NewReader(body))
	req.Header.Set("X-Forwarded-For", sender)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	return recorder.Code, recorder.Result().Header, recorder.Body.String()
}

// sample is a sample as a game sends it, with the frame measures.
const sample = `{"clock_ms": 10000, "outcome": "playing", "infected": 1, "uninfected": 5, "dead": 0,
	"npcs": 5, "wary": 1, "watching": 0, "suspicion_max": 30, "suspicion_mean": 6,
	"alarms_raised_now": 0, "alarms_raised": 0, "alarms_answered": 0, "alarms_cleared": 0,
	"npcs_wary": 1, "npcs_alerted": 0, "infections_started": 0, "infections_completed": 0,
	"switches": 0, "deaths": 0, "breaches": 0,
	"frame_ms_p50": 16.6, "frame_ms_p99": 20.1, "frame_ms_max": 31, "update_ms_p99": 1.2,
	"fps": 60, "cpu_ms": 4.5, "gc_pause_ms_max": 0.3}`

// batch returns a batch of the given header fields, laid over a good header, and samples.
func batch(header string, samples ...string) string {
	fields := `"schema": 1, "session": "6f1c2a9e-77b4", "seq": 1, "version": "v0.4.0", "os": "darwin", "arch": "arm64", "map": "builtin", "sample_every_ms": 10000`
	if header != "" {
		fields = header
	}

	return fmt.Sprintf(`{%s, "samples": [%s]}`, fields, strings.Join(samples, ","))
}

func TestABatchOfStatsIsKeptAsALineOfTheDayWithoutTheSender(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{at: time.Date(2026, 12, 22, 23, 59, 0, 0, time.UTC)}
	server := statsServer(t, dir, clock, defaultLimits)

	status, _, body := sendStatsFrom(t, server, statsSender, batch("", sample, sample))
	require.Equal(t, http.StatusAccepted, status, body)
	assert.Empty(t, body, "the sender is told nothing")

	clock.advance(2 * time.Minute)
	status, _, _ = sendStatsFrom(t, server, statsSender, batch("", sample))
	require.Equal(t, http.StatusAccepted, status)

	first, err := os.ReadFile(filepath.Join(dir, statsDir, "2026-12-22.jsonl"))
	require.NoError(t, err)
	assert.NotContains(t, string(first), statsSender, "nothing of who sent it is kept")
	assert.NotContains(t, string(first), "192.0.2.1", "nor of the connection")

	lines := strings.Split(strings.TrimSuffix(string(first), "\n"), "\n")
	require.Len(t, lines, 1)

	var stored storedBatch
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &stored))
	assert.Equal(t, clock.at.Add(-2*time.Minute), stored.Received)
	assert.Equal(t, "6f1c2a9e-77b4", stored.Session)
	require.Len(t, stored.Samples, 2)
	assert.Equal(t, 30, stored.Samples[0].SuspicionMax)
	require.NotNil(t, stored.Samples[0].FrameMsP99)
	assert.InDelta(t, 20.1, *stored.Samples[0].FrameMsP99, 1e-9)

	_, err = os.Stat(filepath.Join(dir, statsDir, "2026-12-23.jsonl"))
	assert.NoError(t, err, "a batch after midnight UTC is in the next day's file")
}

func TestABatchThatIsNotOneTheServerKeepsIsRefused(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	dir := t.TempDir()
	server := statsServer(t, dir, clock, defaultLimits)

	tooMany := make([]string, maxStatsSamples+1)
	for i := range tooMany {
		tooMany[i] = sample
	}

	for name, body := range map[string]string{
		"another schema":      batch(`"schema": 2, "session": "a", "seq": 1, "map": "builtin", "sample_every_ms": 10000`, sample),
		"no schema":           batch(`"session": "a", "seq": 1, "map": "builtin", "sample_every_ms": 10000`, sample),
		"an unknown field":    batch(`"schema": 1, "session": "a", "seq": 1, "map": "builtin", "sample_every_ms": 10000, "user": "me"`, sample),
		"an unknown measure":  batch("", strings.Replace(sample, `"fps"`, `"position_x": 3, "fps"`, 1)),
		"no session":          batch(`"schema": 1, "seq": 1, "map": "builtin", "sample_every_ms": 10000`, sample),
		"a session of spaces": batch(`"schema": 1, "session": "a b", "seq": 1, "map": "builtin", "sample_every_ms": 10000`, sample),
		"no seq":              batch(`"schema": 1, "session": "a", "map": "builtin", "sample_every_ms": 10000`, sample),
		"another map":         batch(`"schema": 1, "session": "a", "seq": 1, "map": "/home/me/map.dat", "sample_every_ms": 10000`, sample),
		"no samples":          batch(""),
		"too many samples":    batch("", tooMany...),
		"an unknown outcome":  batch("", strings.Replace(sample, `"playing"`, `"paused"`, 1)),
		"a negative count":    batch("", strings.Replace(sample, `"deaths": 0`, `"deaths": -1`, 1)),
		"a negative measure":  batch("", strings.Replace(sample, `"fps": 60`, `"fps": -60`, 1)),
		"a count of text":     batch("", strings.Replace(sample, `"deaths": 0`, `"deaths": "none"`, 1)),
		"more after it":       batch("", sample) + `{}`,
		"not JSON":            `samples`,
	} {
		status, _, _ := sendStatsFrom(t, server, statsSender, body)
		assert.Equal(t, http.StatusBadRequest, status, name)
	}

	status, _, _ := sendStatsFrom(t, server, statsSender, batch("", sample)+strings.Repeat(" ", maxStatsBody))
	assert.Equal(t, http.StatusRequestEntityTooLarge, status, "a body past the limit")

	entries, err := os.ReadDir(filepath.Join(dir, statsDir))
	if err == nil {
		for _, entry := range entries {
			info, err := entry.Info()
			require.NoError(t, err)
			assert.Zero(t, info.Size(), "nothing refused is kept")
		}
	}
}

func TestOneSenderIsHeldToItsShareOfBatches(t *testing.T) {
	clock := &fakeClock{at: time.Unix(1_000_000, 0)}
	server := statsServer(t, t.TempDir(), clock, defaultLimits)

	accepted := 0
	for range defaultLimits.statsPerWindow + 10 {
		if status, _, _ := sendStatsFrom(t, server, statsSender, batch("", sample)); status == http.StatusAccepted {
			accepted++
		}
	}
	assert.Equal(t, defaultLimits.statsPerWindow, accepted)

	status, header, _ := sendStatsFrom(t, server, statsSender, batch("", sample))
	assert.Equal(t, http.StatusTooManyRequests, status)
	assert.NotEmpty(t, header.Get("Retry-After"), "the game is told how long to wait")

	status, _, _ = sendStatsFrom(t, server, "203.0.113.10", batch("", sample))
	assert.Equal(t, http.StatusAccepted, status, "another sender is not affected")

	status, _ = sendFrom(t, server, statsSender, `{"text": "a wish"}`)
	assert.Equal(t, http.StatusCreated, status, "nor is the same sender's feedback")
}

func TestADayWhoseFileIsFullTakesNoMoreUntilTheNext(t *testing.T) {
	clock := &fakeClock{at: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}
	lim := defaultLimits
	lim.statsMaxDayBytes = 4 << 10
	server := statsServer(t, t.TempDir(), clock, lim)

	status := http.StatusAccepted
	sent := 0
	for status == http.StatusAccepted {
		status, _, _ = sendStatsFrom(t, server, statsSender, batch("", sample))
		sent++
		require.Less(t, sent, 100, "the day never filled")
	}
	assert.Equal(t, http.StatusInsufficientStorage, status)
	assert.Greater(t, sent, 2)

	clock.advance(24 * time.Hour)
	status, _, _ = sendStatsFrom(t, server, statsSender, batch("", sample))
	assert.Equal(t, http.StatusAccepted, status, "the next day has room")
}

func TestStatsAreReadWithThePasswordAndNotServed(t *testing.T) {
	dir := t.TempDir()
	clock := &fakeClock{at: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}
	server := statsServer(t, dir, clock, defaultLimits)

	status, body := admin(t, server, testPassword, http.MethodGet, "/admin/stats", "")
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"days": []}`, body, "no day has stats yet")

	for range 2 {
		status, _, _ := sendStatsFrom(t, server, statsSender, batch("", sample))
		require.Equal(t, http.StatusAccepted, status)
	}

	file := filepath.Join(dir, statsDir, "2026-12-22.jsonl")
	info, err := os.Stat(file)
	require.NoError(t, err)

	status, body = admin(t, server, testPassword, http.MethodGet, "/admin/stats", "")
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, fmt.Sprintf(`{"days": [{"date": "2026-12-22", "bytes": %d}]}`, info.Size()), body)

	stored, err := os.ReadFile(file)
	require.NoError(t, err)
	status, body = admin(t, server, testPassword, http.MethodGet, "/admin/stats/2026-12-22", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, string(stored), body)

	for _, date := range []string{"2026-12-21", "..%2Ffeedback%2Ffeedback", "today"} {
		status, _ = admin(t, server, testPassword, http.MethodGet, "/admin/stats/"+date, "")
		assert.Equal(t, http.StatusNotFound, status, date)
	}

	for _, password := range []string{"", "wrong"} {
		for _, path := range []string{"/admin/stats", "/admin/stats/2026-12-22"} {
			status, body := admin(t, server, password, http.MethodGet, path, "")
			assert.Equal(t, http.StatusUnauthorized, status, path)
			assert.NotContains(t, body, "6f1c2a9e", path)
		}
	}

	for _, path := range []string{"/assets/stats/2026-12-22.jsonl", "/assets/stats/", "/assets/stats", "/assets/./stats/2026-12-22.jsonl", "/assets/x/../stats/2026-12-22.jsonl"} {
		status, body := get(t, server, path)
		assert.Equal(t, http.StatusNotFound, status, path)
		assert.NotContains(t, body, "6f1c2a9e", path)
	}
}

func TestDaysOfStatsPastKeepingArePrunedWithTheFirstBatchOfADay(t *testing.T) {
	dir := t.TempDir()
	stats := filepath.Join(dir, statsDir)
	require.NoError(t, os.MkdirAll(stats, 0o700))
	for _, name := range []string{"2026-11-01.jsonl", "2026-11-21.jsonl", "2026-11-22.jsonl", "notes.txt", "2026-01-01.json"} {
		require.NoError(t, os.WriteFile(filepath.Join(stats, name), []byte("{}\n"), 0o600))
	}

	clock := &fakeClock{at: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}
	server := statsServer(t, dir, clock, defaultLimits)
	status, _, _ := sendStatsFrom(t, server, statsSender, batch("", sample))
	require.Equal(t, http.StatusAccepted, status)

	var names []string
	entries, err := os.ReadDir(stats)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	// Thirty days back from noon on the 22nd is noon on the 22nd of November, which is a day
	// still being kept; the 21st ended before it.
	assert.Equal(t, []string{"2026-01-01.json", "2026-11-22.jsonl", "2026-12-22.jsonl", "notes.txt"}, names)
}
