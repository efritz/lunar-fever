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
	result := OnMap(maps.NewTestMap()).Run(infectionScenario(t, "carrier-stands"))

	require.Len(t, result.Infections, 1)
	assert.Equal(t, "npc", result.Infections[0].Actor)
	assert.InDelta(t, world.DefaultTuning().Body.InfectionMs, result.Infections[0].TimeMs, 100)
}

func TestTheFeverWinsWhenTheCarrierInfectsTheLastHost(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(infectionScenario(t, "carrier-spreads"))

	assert.True(t, result.HasPlayer)
	assert.Equal(t, world.Won, result.Outcome)
	assert.InDelta(t, world.DefaultTuning().Body.InfectionMs, result.OutcomeAtMs, 100, "when the npc is infected")
	assert.Equal(t, world.Hosts{Infected: 2}, result.Hosts)
}

func TestTheFeverIsStillBeingPlayedWithAHostLeft(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(infectionScenario(t, "carrier-stands"))

	assert.Equal(t, world.Playing, result.Outcome)
	assert.Equal(t, int64(-1), result.OutcomeAtMs)
	assert.Equal(t, world.Hosts{Infected: 2, Uninfected: 2}, result.Hosts, "the far one and the one behind the stub are not infected")
}

func TestTheFeverLosesWhenTheAirGoesAndTheCarrierDies(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(infectionScenario(t, "carrier-vented"))

	assert.Equal(t, world.Lost, result.Outcome)
	assert.Positive(t, result.OutcomeAtMs)
	assert.Less(t, result.OutcomeAtMs, int64(25000))
	assert.Zero(t, result.Hosts.Infected, "the carrier is dead, and nobody else was infected")
}

func TestACarrierThatWalksPastInfectsNobody(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(infectionScenario(t, "carrier-passes"))

	assert.Empty(t, result.Infections)
}

func TestInfectionScenariosAreTheSameOnEveryRunAndLeaveTheSimulationAsItWas(t *testing.T) {
	sim := OnMap(maps.NewTestMap())
	first := sim.Run(infectionScenario(t, "carrier-stands"))
	second := sim.Run(infectionScenario(t, "carrier-stands"))

	assert.Equal(t, first.Infections, second.Infections)
	_, ok := sim.ctx.Controlled()
	assert.False(t, ok, "the carrier is gone with the run")
}
