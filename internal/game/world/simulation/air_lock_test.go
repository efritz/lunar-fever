package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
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

// An npc in a suit with the helmet shut crosses to the room with no air whole, and one with the
// helmet open is as hurt as one with no suit at all.
func TestAnNpcInASealedSuitCrossesToTheSurfaceWhole(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	health := func(name string) float32 {
		result := sim.Run(airLockScenario(t, name))
		require.Empty(t, result.Problems)

		return result.Tracks[0].Metrics().EndHealth
	}

	bare, open, sealed := health("air-lock-out"), health("air-lock-out-open"), health("air-lock-out-sealed")
	assert.Equal(t, float32(100), sealed)
	assert.Less(t, open, float32(100))
	assert.InDelta(t, bare, open, 0.01, "an open helmet is no protection")
}

// An npc goes through the door that is left of an air lock whose other door is breached: the door
// opens for nobody who is near it, and the npc opens it on its way, and shuts it behind it.
func TestAnNpcGoesThroughTheDoorLeftOfABreachedAirLock(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())
	doorOut := maps.EdgeRef{Row: 2, Col: 5, Edge: maps.EastEdge}

	var everOpen, heldAtEnd bool
	result := sim.Run(Scenario{
		Name: "air-lock-door-alone", Start: maps.TileCenter(2, 2), Inputs: []Input{{Target: maps.TileCenter(2, 8)}}, DurationMs: 30000,
		Base:     level.Level{AirLocks: []maps.Tile{maps.AirLockTestChamber}},
		Breaches: []Breach{{EdgeRef: maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}}},
		Each: func(ctx *world.World, _ int64) {
			require.True(t, ctx.IsAirLockDoor(doorOut))
			everOpen = everOpen || ctx.DoorHeld(doorOut)
			heldAtEnd = ctx.DoorHeld(doorOut)
		},
	})
	require.Empty(t, result.Problems)
	require.True(t, result.Breached())

	assert.NotEqual(t, int64(-1), result.Tracks[0].Metrics().ArrivedAtMs, "the npc arrives")
	assert.True(t, everOpen, "the npc asked for the door")
	assert.False(t, heldAtEnd, "and shut it behind it")
}
