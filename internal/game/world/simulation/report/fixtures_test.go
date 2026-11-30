package report

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
	"github.com/stretchr/testify/require"
)

// click sends an npc to the center of a tile.
func click(atMs int64, row, col int) simulation.Input {
	return simulation.Input{AtMs: atMs, Target: maps.TileCenter(row, col)}
}

func breachScenario(t *testing.T, name string) simulation.Scenario {
	t.Helper()

	for _, scenario := range simulation.BreachScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no breach scenario is named "+name)
	return simulation.Scenario{}
}
