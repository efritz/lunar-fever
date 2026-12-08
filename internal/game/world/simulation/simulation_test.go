package simulation

import (
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// maxOffMesh is how far outside the navigation mesh a body's center may stray. The collision
// response pushes bodies about a little, but an npc that ends up much further than this from
// the mesh has walked into a wall's margin.
const maxOffMesh = float32(8)

func click(atMs int64, row, col int) Input {
	return Input{AtMs: atMs, Target: maps.TileCenter(row, col)}
}

func assertArrived(t *testing.T, track Track, withinMs int64) {
	t.Helper()

	metrics := track.Metrics()
	if assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), "%s did not arrive: %+v", track.Actor.Name, metrics) {
		assert.LessOrEqual(t, metrics.ArrivedAtMs, withinMs, "%s arrived late: %+v", track.Actor.Name, metrics)
	}
	assert.Less(t, metrics.RemainingDist, float32(64), "%s ended near its target", track.Actor.Name)
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh, "%s stayed on the mesh", track.Actor.Name)
}

func TestSimulationLoneNpcArrives(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	for _, scenario := range []Scenario{
		{Name: "across-the-base", Start: maps.TileCenter(1, 1), Inputs: []Input{click(0, 12, 10)}, DurationMs: 30000},
		{Name: "through-door", Start: maps.TileCenter(1, 5), Inputs: []Input{click(0, 5, 6)}, DurationMs: 20000},
		{Name: "around-bend", Start: maps.TileCenter(4, 1), Inputs: []Input{click(0, 12, 3)}, DurationMs: 30000},
	} {
		t.Run(scenario.Name, func(t *testing.T) {
			result := sim.Run(scenario)
			require.Len(t, result.Tracks, 1)
			assertArrived(t, result.Tracks[0], scenario.DurationMs-5000)
		})
	}
}

// The npc of a simulation persists between scenarios, so one that ran out of health in a
// scenario (it was put where there is no air) is whole at the start of the next.
func TestSimulationNpcThatFellStartsTheNextScenarioWhole(t *testing.T) {
	sim := OnMap(maps.NewTestMap())
	scenario := Scenario{Name: "across-the-base", Start: maps.TileCenter(1, 1), Inputs: []Input{click(0, 12, 10)}, DurationMs: 30000}

	world.Damage(sim.ctx, sim.npc.entity, 1000)
	require.True(t, sim.ctx.Fallen(sim.npc.entity))

	result := sim.Run(scenario)
	assertArrived(t, result.Tracks[0], scenario.DurationMs-5000)
	assert.False(t, sim.ctx.Fallen(sim.npc.entity))
}

func TestRandomScenariosStartAndEndWhereAScientistCanBreathe(t *testing.T) {
	sim := New(level.Default())

	for _, scenario := range RandomScenarios(sim, 40, 1, 0, false) {
		assert.True(t, sim.breathable(scenario.Start), "%s starts in air", scenario.Name)
		assert.True(t, sim.breathable(scenario.Inputs[0].Target), "%s ends in air", scenario.Name)
	}
}

func TestSimulationUnreachableTarget(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	// The sealed closet cannot be reached, so the npc never gets there
	result := sim.Run(Scenario{Start: maps.TileCenter(9, 4), Inputs: []Input{click(0, 11, 1)}, DurationMs: 3000})
	metrics := result.Tracks[0].Metrics()
	assert.Less(t, metrics.ArrivedAtMs, int64(0))
	assert.Greater(t, metrics.RemainingDist, float32(64))
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh)
}

func TestSimulationTargetOutsideBase(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	// A target outside the base is reached by walking to the nearest point of the mesh
	result := sim.Run(Scenario{Start: maps.TileCenter(10, 5), Inputs: []Input{{Target: math.Vector{X: 760, Y: 420}}}, DurationMs: 20000})
	metrics := result.Tracks[0].Metrics()
	assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), metrics)
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh)
}

func TestSimulationHeadOnInCorridor(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	for _, behavior := range []npc.Behavior{npc.BehaviorReroute, npc.BehaviorWait} {
		t.Run(behavior.Letter(), func(t *testing.T) {
			result := sim.Run(Scenario{
				Start:      maps.TileCenter(4, 8),
				Inputs:     []Input{click(0, 10, 8)},
				Behavior:   behavior,
				Others:     []Actor{{Name: "npc-2", Start: maps.TileCenter(10, 8), Inputs: []Input{click(0, 4, 8)}, Behavior: behavior}},
				DurationMs: 40000,
			})

			require.Len(t, result.Tracks, 2)
			for _, track := range result.Tracks {
				assertArrived(t, track, 35000)
			}
		})
	}
}

func TestSimulationHeadOnInRoom(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	result := sim.Run(Scenario{
		Start:      maps.TileCenter(2, 6),
		Inputs:     []Input{click(0, 2, 10)},
		Others:     []Actor{{Name: "npc-2", Start: maps.TileCenter(2, 10), Inputs: []Input{click(0, 2, 6)}}},
		DurationMs: 20000,
	})

	for _, track := range result.Tracks {
		assertArrived(t, track, 15000)
	}
}

func TestSimulationSharedTarget(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	result := sim.Run(Scenario{
		Start:      maps.TileCenter(9, 8),
		Inputs:     []Input{click(0, 12, 9)},
		Others:     []Actor{{Name: "npc-2", Start: maps.TileCenter(12, 7), Inputs: []Input{click(0, 12, 9)}}},
		DurationMs: 20000,
	})

	// Only one of them fits on the target, so the other settles next to it
	var ends []math.Vector
	for _, track := range result.Tracks {
		metrics := track.Metrics()
		assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), "%s: %+v", track.Actor.Name, metrics)
		assert.Less(t, metrics.RemainingDist, float32(3*64), "%s ended near the target", track.Actor.Name)
		ends = append(ends, track.Frames[len(track.Frames)-1].Position)
	}
	assert.GreaterOrEqual(t, ends[0].Sub(ends[1]).Len(), 2*constants.AgentRadius-4, "two bodies that close are touching, so they do not end on top of one another")
}

func TestSimulationMixedCrowdStaysOnMesh(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	// Npcs of every behavior criss-crossing the test map through its doors and corridors.
	// Whether they all arrive depends on how they sort themselves out, so only the coarse
	// outcomes are checked.
	others := []Actor{
		{Name: "wait", Start: maps.TileCenter(4, 9), Inputs: []Input{click(0, 2, 2)}, Behavior: npc.BehaviorWait},
		{Name: "hold", Start: maps.TileCenter(10, 4), Inputs: []Input{click(0, 3, 7)}, Behavior: npc.BehaviorHold},
		{Name: "shove", Start: maps.TileCenter(12, 10), Inputs: []Input{click(0, 4, 4)}, Behavior: npc.BehaviorShove},
	}

	start := time.Now()
	result := sim.Run(Scenario{Start: maps.TileCenter(1, 1), Inputs: []Input{click(0, 12, 9)}, Others: others, DurationMs: 30000})
	t.Logf("simulated %d steps in %s", len(result.Tracks[0].Frames), time.Since(start))

	arrived := 0
	for _, track := range result.Tracks {
		metrics := track.Metrics()
		t.Logf("%s %+v", track.Actor.Name, metrics)

		assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh, "%s stayed on the mesh", track.Actor.Name)
		if metrics.ArrivedAtMs >= 0 {
			arrived++
		}
	}
	assert.GreaterOrEqual(t, arrived, len(result.Tracks)/2, "most of the crowd arrives")
}

func TestBlockString(t *testing.T) {
	names := map[Block]string{BlockNone: "none", BlockMoving: "moving", BlockIdle: "idle", BlockDeadlock: "deadlock", BlockBusy: "busy"}
	for block, name := range names {
		assert.Equal(t, name, block.String())
	}
}

// A scenario places a switch, and an air lock beside it, as a level does, with no field of its
// own for either, and the world the simulation was made with is left as it was.
func TestAScenarioPlacesWhatALevelPlaces(t *testing.T) {
	sim := OnMap(maps.NewAirLockTestMap())

	var switches, locks int
	scenario := Scenario{
		Name: "placed", Start: maps.TileCenter(1, 1), DurationMs: 100,
		Base: level.Level{
			AirLocks: []maps.Tile{maps.AirLockTestChamber, {Row: 1, Col: 1}},
			Switches: []maps.Tile{{Row: 1, Col: 6}},
		},
		Each: func(ctx *world.World, _ int64) { switches, locks = len(ctx.Switches()), len(ctx.AirLocks()) },
	}

	result := sim.Run(scenario)
	assert.Equal(t, 1, switches)
	assert.Equal(t, 1, locks)
	require.Len(t, result.Problems, 1, "room A has one doorway, and is not an air lock")

	assert.Empty(t, sim.ctx.Switches())
	assert.Empty(t, sim.ctx.AirLocks())
}

func TestSimulationPlacesTheBaseOfALevelAndNobodyElse(t *testing.T) {
	lvl := level.Level{
		TileMap:  maps.NewAirLockTestMap(),
		Player:   maps.TileCenter(1, 1),
		Npcs:     []npc.Spawn{{Position: maps.TileCenter(1, 2)}},
		AirLocks: []maps.Tile{maps.AirLockTestChamber, {Row: 1, Col: 1}},
	}

	sim := New(lvl)
	require.Len(t, sim.Problems(), 1, "room A has one doorway, and is not an air lock")
	assert.Contains(t, sim.Problems()[0].Error(), "row 1 and column 1")
	assert.Len(t, sim.ctx.AirLocks(), 1)

	// Its own npc is the only one in it: the player and the npcs of the level are not placed
	assert.Len(t, sim.ctx.NpcCollection.Entities(), 1)
	assert.Empty(t, sim.ctx.PlayerCollection.Entities())
}
