package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func infectionScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range InfectionScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no infection scenario is named "+name)
	return Scenario{}
}

func TestACarrierThatStandsInfectsTheNpcBesideItAfterTheTimeAndNoOthers(t *testing.T) {
	result := New(maps.NewTestMap()).Run(infectionScenario(t, "carrier-stands"))

	require.Len(t, result.Infections, 1)
	assert.Equal(t, "npc", result.Infections[0].Actor)
	assert.InDelta(t, world.InfectionMs, result.Infections[0].TimeMs, 100)
}

func TestACarrierThatWalksPastInfectsNobody(t *testing.T) {
	result := New(maps.NewTestMap()).Run(infectionScenario(t, "carrier-passes"))

	assert.Empty(t, result.Infections)
}

func TestInfectionScenariosAreTheSameOnEveryRunAndLeaveTheSimulationAsItWas(t *testing.T) {
	sim := New(maps.NewTestMap())
	first := sim.Run(infectionScenario(t, "carrier-stands"))
	second := sim.Run(infectionScenario(t, "carrier-stands"))

	assert.Equal(t, first.Infections, second.Infections)
	_, ok := sim.ctx.Controlled()
	assert.False(t, ok, "the carrier is gone with the run")
}
