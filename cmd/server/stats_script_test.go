package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scripts/stats.sh is how the play stats are read, and nothing compiles it against the routes it
// calls. This runs it against a server.
func TestStatsScript(t *testing.T) {
	for _, tool := range []string{"bash", "curl", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}

	clock := &fakeClock{at: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)}
	handler := statsServer(t, t.TempDir(), clock, defaultLimits)
	server := httptest.NewServer(handler)
	defer server.Close()

	// run runs the script with the given password and returns what it printed and its exit code.
	run := func(password string, args ...string) (string, int) {
		cmd := exec.Command("../../scripts/stats.sh", args...)
		cmd.Env = append(os.Environ(), "STATS_URL="+server.URL, "AUTH_PASSWORD="+password)

		output, err := cmd.CombinedOutput()
		if err != nil {
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "%s", output)

			return string(output), exit.ExitCode()
		}

		return string(output), 0
	}

	output, code := run(testPassword, "list")
	require.Zero(t, code, output)
	assert.Equal(t, "0 days\n", output)

	won := strings.Replace(strings.Replace(sample, `"playing"`, `"won"`, 1), `"infections_completed": 0`, `"infections_completed": 2`, 1)
	for _, body := range []string{
		batch("", sample, sample),
		batch(`"schema": 1, "session": "6f1c2a9e-77b4", "seq": 2, "version": "v0.4.0", "os": "darwin", "arch": "arm64", "map": "builtin", "sample_every_ms": 10000`, won),
		batch(`"schema": 1, "session": "0b3d", "seq": 1, "version": "v0.4.1", "os": "windows", "arch": "amd64", "map": "saved", "sample_every_ms": 10000`, sample),
	} {
		status, _, answer := sendStatsFrom(t, handler, statsSender, body)
		require.Equal(t, http.StatusAccepted, status, answer)
	}

	output, code = run(testPassword, "list")
	require.Zero(t, code, output)
	assert.Regexp(t, `(?m)^2026-12-22  \d+ bytes$`, output)
	assert.Contains(t, output, "1 days")

	output, code = run(testPassword, "get", "2026-12-22")
	require.Zero(t, code, output)
	assert.Len(t, strings.Split(strings.TrimSuffix(output, "\n"), "\n"), 3, "a line a batch")
	assert.Contains(t, output, `"session":"0b3d"`)

	output, code = run(testPassword, "summary", "2026-12-22")
	require.Zero(t, code, output)
	assert.Contains(t, output, "3 batches from 2 sessions, 4 samples")
	assert.Contains(t, output, "versions: v0.4.0 1, v0.4.1 1")
	assert.Contains(t, output, "platforms: darwin/arm64 1, windows/amd64 1")
	assert.Contains(t, output, "games ending: playing 1, won 1")
	assert.Contains(t, output, "infections: 0 started, 2 completed")
	assert.Contains(t, output, "frames: worst p99 20.1 ms, longest 31 ms")

	// What the server refuses is a 1, and what could not be asked a 2
	output, code = run(testPassword, "get", "2026-12-21")
	assert.Equal(t, 1, code, output)
	output, code = run("wrong", "list")
	assert.Equal(t, 1, code, output)
	assert.NotContains(t, output, "wrong")

	output, code = run("", "list")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword, "get", "today")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword, "get", "2026-12-22; echo")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword)
	assert.Equal(t, 2, code, output)
	assert.Contains(t, output, "summary <date>")
}
