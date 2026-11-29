package profiling

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

func TestOptionsFromEnv(t *testing.T) {
	t.Setenv("LUNAR_FEVER_PPROF", "1")
	t.Setenv("LUNAR_FEVER_PROFILE_DIR", "out")
	t.Setenv("LUNAR_FEVER_PROFILE_SECONDS", "2.5")
	t.Setenv("LUNAR_FEVER_CPUPROFILE", "cpu")
	t.Setenv("LUNAR_FEVER_MEMPROFILE", "mem")

	opts, err := OptionsFromEnv()
	require.NoError(t, err)
	assert.Equal(t, "cpu", opts.CPUProfile)
	assert.Equal(t, "mem", opts.MemProfile)
	assert.Equal(t, "localhost:6060", opts.Addr)
	assert.Equal(t, "out", opts.Dir)
	assert.Equal(t, 2500*time.Millisecond, opts.Duration)
	assert.True(t, opts.Active())
}

func TestOptionsFromEnvRejectsBadDuration(t *testing.T) {
	t.Setenv("LUNAR_FEVER_PROFILE_SECONDS", "soon")

	_, err := OptionsFromEnv()
	assert.Error(t, err)
}

func TestNoOptionsDoNothing(t *testing.T) {
	for _, name := range []string{"LUNAR_FEVER_PPROF", "LUNAR_FEVER_PROFILE_DIR", "LUNAR_FEVER_PROFILE_SECONDS", "LUNAR_FEVER_TELEMETRY", "LUNAR_FEVER_CPUPROFILE", "LUNAR_FEVER_MEMPROFILE"} {
		t.Setenv(name, "")
	}

	opts, err := OptionsFromEnv()
	require.NoError(t, err)
	assert.False(t, opts.Active())

	session, err := Start(opts)
	require.NoError(t, err)
	assert.False(t, telemetry.Enabled())
	assert.False(t, session.ShouldStop())
	assert.NoError(t, session.Stop())
}

func TestSessionWritesProfilesAndStopsAtDeadline(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")

	session, err := Start(Options{Dir: dir, Duration: 20 * time.Millisecond})
	require.NoError(t, err)
	assert.True(t, telemetry.Enabled())
	assert.False(t, session.ShouldStop())

	span := telemetry.Start("work")
	span.End()

	time.Sleep(30 * time.Millisecond)
	assert.True(t, session.ShouldStop())

	require.NoError(t, session.Stop())
	assert.False(t, telemetry.Enabled())

	for _, name := range []string{"cpu.pprof", "heap.pprof", "allocs.pprof", "telemetry.txt", "telemetry.json"} {
		info, err := os.Stat(filepath.Join(dir, name))
		require.NoError(t, err, name)
		assert.NotZero(t, info.Size(), name)
	}
}

func TestCPUProfileAloneLeavesTelemetryOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cpu.pprof")

	session, err := Start(Options{CPUProfile: path})
	require.NoError(t, err)
	assert.False(t, telemetry.Enabled())
	require.NoError(t, session.Stop())

	_, err = os.Stat(path)
	assert.NoError(t, err)
}

func TestTelemetryHandler(t *testing.T) {
	telemetry.Enable()
	defer telemetry.Disable()

	span := telemetry.Start("frame")
	span.End()

	handler := newHandler()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/debug/telemetry", nil))
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Body.String(), "frame")

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/debug/telemetry?format=json&reset=1", nil))
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	assert.Contains(t, response.Body.String(), `"path": "frame"`)

	// The reset happens after the answer, so what was asked for is not cleared
	assert.Empty(t, telemetry.Take().Spans)

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/debug/pprof/heap?debug=1", nil))
	assert.Equal(t, http.StatusOK, response.Code)
}
