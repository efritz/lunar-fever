package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func airLockScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range AirLockScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no air lock scenario is named "+name)
	return Scenario{}
}

func TestAirLockScenariosHaveDistinctNames(t *testing.T) {
	seen := map[string]struct{}{}
	for _, scenarios := range [][]Scenario{FixedScenarios(), BreachScenarios(), AirLockScenarios()} {
		for _, scenario := range scenarios {
			_, dup := seen[scenario.Name]
			assert.False(t, dup, "%s is defined twice", scenario.Name)
			seen[scenario.Name] = struct{}{}
		}
	}
}

// lowestPressureOfA runs a scenario and returns the lowest pressure that the room of the air
// lock test map that the air lock opens off had at the end of any update.
func lowestPressureOfA(sim *Simulation, scenario Scenario) (Result, float32) {
	lowest := float32(1)
	scenario.Each = func(ctx *world.World, _ int64) {
		lowest = min(lowest, ctx.RoomState(ctx.Rooms.At(2, 1)).Pressure)
	}

	return sim.Run(scenario), lowest
}

// An npc goes from a room with air to a room with none through the air lock between them, and
// the room it left keeps its air.
func TestAnNpcGoesThroughAnAirLockAndTheAirStays(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	result, lowest := lowestPressureOfA(sim, airLockScenario(t, "air-lock-out"))
	require.Empty(t, result.Problems)
	require.True(t, result.Breached())

	assert.NotEqual(t, int64(-1), result.Tracks[0].Metrics().ArrivedAtMs, "the npc arrives")
	assert.Zero(t, result.OpenTogetherMs)
	assert.Equal(t, float32(1), lowest, "the air of room A is where it was the whole way")
}

// Two npcs who come from both sides of an air lock at once are never let through together, and
// both arrive: the one who comes second waits for the first to be through, and they do not wait
// for each other for good.
func TestNpcsFromBothSidesOfAnAirLockAreNeverInBothDoorsAtOnce(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	result := sim.Run(airLockScenario(t, "air-lock-both-ways"))
	require.Empty(t, result.Problems)
	assert.Zero(t, result.OpenTogetherMs)

	for _, track := range result.Tracks {
		assert.NotEqual(t, int64(-1), track.Metrics().ArrivedAtMs, "%s arrives", track.Actor.Name)
	}
}

// With room B breached the air of room A is where it was whichever way the npcs come, since the
// chamber is brought to the air of each side before its door opens.
func TestNpcsFromBothSidesOfABreachedAirLockLeaveRoomAItsAir(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	result, lowest := lowestPressureOfA(sim, airLockScenario(t, "air-lock-both-ways-breached"))
	require.Empty(t, result.Problems)
	assert.Zero(t, result.OpenTogetherMs)
	assert.Equal(t, float32(1), lowest, "the air of room A is where it was the whole way")

	for _, track := range result.Tracks {
		assert.NotEqual(t, int64(-1), track.Metrics().ArrivedAtMs, "%s arrives", track.Actor.Name)
	}
}

// Each npc shuts the doorway it opened behind it, so that no doorway is left held, which
// would keep the other of the chamber shut for good.
func TestNpcsLeaveNoDoorwayOfAnAirLockHeld(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	for _, name := range []string{"air-lock-out", "air-lock-both-ways"} {
		scenario := airLockScenario(t, name)

		var heldAtEnd []maps.EdgeRef
		scenario.Each = func(ctx *world.World, _ int64) {
			heldAtEnd = heldAtEnd[:0]
			for _, lock := range ctx.AirLocks() {
				for _, doorway := range lock.Doorways {
					if ctx.DoorHeld(doorway[0]) {
						heldAtEnd = append(heldAtEnd, doorway[0])
					}
				}
			}
		}

		result := sim.Run(scenario)
		require.Empty(t, result.Problems)
		assert.Empty(t, heldAtEnd, "%s ends with every doorway asked to shut", name)
	}
}
