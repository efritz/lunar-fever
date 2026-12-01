package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scripts/feedback.sh is how the feedback is read and managed, and nothing compiles it
// against the routes it calls. This runs it against a server.
func TestFeedbackScript(t *testing.T) {
	for _, tool := range []string{"bash", "curl", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}

	handler := newTestServer(t, t.TempDir())
	server := httptest.NewServer(handler)
	defer server.Close()

	// run runs the script with the given password and returns what it printed and its exit code.
	run := func(password string, args ...string) (string, int) {
		cmd := exec.Command("../../scripts/feedback.sh", args...)
		cmd.Env = append(os.Environ(), "FEEDBACK_URL="+server.URL, "AUTH_PASSWORD="+password)

		output, err := cmd.CombinedOutput()
		if err != nil {
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "%s", output)

			return string(output), exit.ExitCode()
		}

		return string(output), 0
	}

	for _, body := range []string{
		`{"text": "doors are slow", "version": "v0.1.2", "os": "darwin"}`,
		`{"text": "more npcs"}`,
		`{"text": "slow doors \u001b[2J\nsecond line"}`,
	} {
		require.Equal(t, http.StatusCreated, send(t, handler, body))
	}

	output, code := run(testPassword, "list")
	require.Zero(t, code, output)
	assert.Contains(t, output, "#1  new  1 report(s)")
	assert.Contains(t, output, "v0.1.2  darwin")
	assert.Contains(t, output, "    doors are slow")
	assert.Contains(t, output, "3 entries, 3 report(s)")
	assert.NotContains(t, output, "\x1b", "what a player typed cannot move the cursor of whoever reads it")
	assert.NotContains(t, output, "\nsecond line")

	output, code = run(testPassword, "consolidate", `Doors open too "slowly"`, "1", "3")
	require.Zero(t, code, output)
	assert.Contains(t, output, "#4 made from 2 entries")

	output, code = run(testPassword, "triage", "4", "goals.md: doors open faster")
	require.Zero(t, code, output)
	assert.Contains(t, output, "#4 triaged")

	output, code = run(testPassword, "edit", "2", "More npcs in the base")
	require.Zero(t, code, output)

	output, code = run(testPassword, "list", "triaged")
	require.Zero(t, code, output)
	assert.Contains(t, output, `#4  triaged  2 report(s)`)
	assert.Contains(t, output, "    note: goals.md: doors open faster")
	assert.Contains(t, output, `    Doors open too "slowly"`)
	assert.NotContains(t, output, "More npcs")

	output, code = run(testPassword, "show", "4")
	require.Zero(t, code, output)
	assert.Contains(t, output, `"sources"`)
	assert.Contains(t, output, `"doors are slow"`)

	output, code = run(testPassword, "reopen", "4")
	require.Zero(t, code, output)
	output, code = run(testPassword, "triage", "4", "done")
	require.Zero(t, code, output)

	output, code = run(testPassword, "clear", "triaged")
	require.Zero(t, code, output)
	assert.Contains(t, output, "1 cleared")

	output, code = run(testPassword, "remove", "2")
	require.Zero(t, code, output)
	assert.Empty(t, listed(t, handler, "").Entries)

	// What the server refuses is a 1, and what could not be asked a 2
	output, code = run(testPassword, "remove", "2")
	assert.Equal(t, 1, code, output)
	output, code = run("wrong", "list")
	assert.Equal(t, 1, code, output)
	assert.NotContains(t, output, "wrong")

	output, code = run("", "list")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword, "clear")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword, "remove", "2; echo")
	assert.Equal(t, 2, code, output)
	output, code = run(testPassword)
	assert.Equal(t, 2, code, output)
	assert.Contains(t, output, "consolidate <text> <id> <id>...")
}
