package gameplay

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/client/settings"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/updates"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// statsServer is a release server that keeps the batches of play stats it is posted.
func statsServer(t *testing.T) func() []map[string]any {
	t.Helper()

	var (
		mu      sync.Mutex
		batches []map[string]any
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		var batch map[string]any
		assert.NoError(t, json.Unmarshal(body, &batch))

		mu.Lock()
		batches = append(batches, batch)
		mu.Unlock()

		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(server.Close)
	t.Setenv(updates.StatsURLEnvVar, server.URL)

	return func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()

		return append([]map[string]any{}, batches...)
	}
}

// A game with play stats turned on sends the end of the game at once, and nothing after it;
// one whose player never turned them on sends nothing.
func TestAGameSendsItsPlayStatsOnlyWhenTheyAreOn(t *testing.T) {
	batches := statsServer(t)

	g, _ := endedGame(t)
	g.screens.StartPlayStats(settings.At(t.TempDir()), "")
	for range 100 {
		g.Update(constants.StepMs, true)
	}
	g.Exit()
	g.screens.PlayStats().Close()
	assert.Empty(t, batches(), "with no settings file, play stats are off")

	g, _ = endedGame(t)
	g.screens.StartPlayStats(settings.At(t.TempDir()), "")
	g.screens.SetSharePlayStats(true)
	session := g.screens.PlayStats()
	for range 100 {
		g.Update(constants.StepMs, true)
	}

	world.Damage(g.World, g.PlayerCollection.Entities()[0], 1000)
	g.Update(constants.StepMs, true)
	g.Exit()
	session.Close()

	require.Len(t, batches(), 1, "the end, and nothing after it")
	batch := batches()[0]
	assert.Equal(t, session.ID(), batch["session"])
	assert.Equal(t, "builtin", batch["map"])

	samples := batch["samples"].([]any)
	require.Len(t, samples, 1)
	assert.Equal(t, "lost", samples[0].(map[string]any)["outcome"])
}
