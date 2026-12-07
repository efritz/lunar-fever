package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func poisonScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range PoisonScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no poison scenario is named "+name)
	return Scenario{}
}

// infectedNames returns who a run infected, in order.
func infectedNames(result Result) []string {
	var names []string
	for _, infection := range result.Infections {
		names = append(names, infection.Actor)
	}

	return names
}

func TestPoisonScenariosHaveDistinctNamesAndReleaseSomething(t *testing.T) {
	seen := map[string]struct{}{}
	for _, scenario := range PoisonScenarios() {
		assert.NotContains(t, seen, scenario.Name)
		seen[scenario.Name] = struct{}{}

		assert.NotEmpty(t, scenario.Releases, scenario.Name)
		assert.NotZero(t, scenario.Seed, "%s names its seed", scenario.Name)
	}
}

func TestPoisonInARoomInfectsTheScientistsNearItAndNoOthers(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-room"))

	require.True(t, result.Poisoned())
	require.Len(t, result.Releases, 1)
	assert.Equal(t, 80, result.Releases[0].Made)

	names := infectedNames(result)
	assert.Contains(t, names, "npc-2")
	assert.Contains(t, names, "npc-3")
	assert.NotContains(t, names, "far", "the far side of the room is out of reach")
	assert.NotContains(t, names, "neighbor", "and so is the room next door")

	for _, infection := range result.Infections {
		assert.Greater(t, infection.TimeMs, result.Releases[0].TimeMs, "nobody is infected before the release")
	}
	assert.NotNil(t, result.Aftermath(), "it ran on a world of its own")
}

func TestAPoisonScenarioRunTwiceWithOneSeedInfectsTheSameBodiesAtTheSameTimes(t *testing.T) {
	for _, scenario := range PoisonScenarios() {
		first := OnMap(maps.NewTestMap()).Run(scenario)
		second := OnMap(maps.NewTestMap()).Run(scenario)

		assert.Equal(t, first.Infections, second.Infections, scenario.Name)
		assert.Equal(t, first.Releases, second.Releases, scenario.Name)
		assert.Equal(t, positions(first), positions(second), scenario.Name)
	}

	// Another seed is another puff, which the count and the times show
	scenario := poisonScenario(t, "poison-room")
	other := scenario
	other.Seed = 2
	assert.NotEqual(t,
		OnMap(maps.NewTestMap()).Run(scenario).Infections,
		OnMap(maps.NewTestMap()).Run(other).Infections,
	)
}

func TestPoisonThatIsCarriedOutThroughAHoleInfectsFewerThanPoisonThatStaysIn(t *testing.T) {
	scenario := poisonScenario(t, "poison-breach")
	require.NotEmpty(t, scenario.Breaches)

	breached := OnMap(maps.NewTestMap()).Run(scenario)
	assert.True(t, breached.Breached())

	scenario.Breaches = nil
	sealed := OnMap(maps.NewTestMap()).Run(scenario)

	assert.NotEmpty(t, sealed.Infections, "left in the room the poison infects")
	assert.Less(t, len(breached.Infections), len(sealed.Infections), "and carried out of it, less so")
	assert.NotContains(t, infectedNames(breached), "neighbor")
}

func TestPoisonInTheWayOfAWalkerInfectsThem(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-walker"))

	assert.Equal(t, []string{"npc"}, infectedNames(result))
	assert.GreaterOrEqual(t, result.Tracks[0].Metrics().ArrivedAtMs, int64(0), "and they get where they were going")
}

func TestARunWithNoPoisonIsWhatItWasAndSaysNothingOfPoison(t *testing.T) {
	scenario := poisonScenario(t, "poison-none")
	result := OnMap(maps.NewTestMap()).Run(scenario)

	assert.False(t, result.Poisoned())
	assert.Empty(t, result.Infections)

	// The same walk with no release at all, on the shared world, is the same run
	scenario.Releases = nil
	assert.Equal(t, positions(OnMap(maps.NewTestMap()).Run(scenario)), positions(result))
}

func TestAPoisonedRunLeavesTheWorldOfTheSimulationAsItWas(t *testing.T) {
	sim := OnMap(maps.NewTestMap())
	fixed := FixedScenarios()[0]

	before := sim.Run(fixed)
	sim.Run(poisonScenario(t, "poison-room"))
	after := sim.Run(fixed)

	assert.Equal(t, positions(before), positions(after), "its poison and its infected are gone with its world")
	assert.Empty(t, after.Infections)
	assert.False(t, after.Poisoned())
}

func TestSummaryCountsReleasesAndTheInfected(t *testing.T) {
	var summary Summary
	summary.Add(OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-room")))
	summary.Add(OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-none")))

	assert.Equal(t, 1, summary.Releases, "a release that made nothing is not counted")
	assert.GreaterOrEqual(t, summary.Infected, 2)
}

func TestPoisonGoesThroughAVentToTheRoomAtItsOtherEnd(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-vent"))

	require.True(t, result.Poisoned())
	assert.Empty(t, result.VentProblems)
	require.Len(t, result.VentArrivals, 1, "poison turns up in the other room")
	assert.Greater(t, result.VentArrivals[0].TimeMs, result.Releases[0].TimeMs)

	names := infectedNames(result)
	assert.NotContains(t, names, "far", "out of reach in the room it was let go in")

	// The same on every run of a seed
	again := OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-vent"))
	assert.Equal(t, result.VentArrivals, again.VentArrivals)
	assert.Equal(t, result.Infections, again.Infections)
}

func TestASporeLaunchedIntoARoomPuffsAtTheWallAndInfectsTheScientistsThere(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(poisonScenario(t, "poison-spore"))

	require.True(t, result.Poisoned())
	require.Len(t, result.Releases, 1)
	assert.True(t, result.Releases[0].Spore())

	names := infectedNames(result)
	assert.Contains(t, names, "npc-2")
	assert.Contains(t, names, "npc-3")
	assert.NotContains(t, names, "far")
	assert.NotContains(t, names, "neighbor")

	for _, infection := range result.Infections {
		assert.Greater(t, infection.TimeMs, result.Releases[0].TimeMs+500, "the spore is in flight first")
	}
}
