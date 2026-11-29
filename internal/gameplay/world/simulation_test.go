package world

import (
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// maxOffMesh is how far outside the navigation mesh a body's center may stray. The collision
// response pushes bodies about a little, but an npc that ends up much further than this from
// the mesh has walked into a wall's margin.
const maxOffMesh = float32(8)

func click(atMs int64, row, col int) SimulationInput {
	return SimulationInput{AtMs: atMs, Target: maps.TileCenter(row, col)}
}

func assertArrived(t *testing.T, track SimulationTrack, withinMs int64) {
	t.Helper()

	metrics := track.Metrics()
	if assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), "%s did not arrive: %s", track.Actor.Name, metrics) {
		assert.LessOrEqual(t, metrics.ArrivedAtMs, withinMs, "%s arrived late: %s", track.Actor.Name, metrics)
	}
	assert.Less(t, metrics.RemainingDist, float32(64), "%s ended near its target", track.Actor.Name)
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh, "%s stayed on the mesh", track.Actor.Name)
}

func TestSimulationLoneNpcArrives(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	for _, scenario := range []SimulationScenario{
		{Name: "across-the-base", Start: maps.TileCenter(1, 1), Inputs: []SimulationInput{click(0, 12, 10)}, DurationMs: 30000},
		{Name: "through-door", Start: maps.TileCenter(1, 5), Inputs: []SimulationInput{click(0, 5, 6)}, DurationMs: 20000},
		{Name: "around-bend", Start: maps.TileCenter(4, 1), Inputs: []SimulationInput{click(0, 12, 3)}, DurationMs: 30000},
	} {
		t.Run(scenario.Name, func(t *testing.T) {
			result := sim.Run(scenario)
			require.Len(t, result.Tracks, 1)
			assertArrived(t, result.Tracks[0], scenario.DurationMs-5000)
		})
	}
}

func TestSimulationUnreachableTarget(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	// The sealed closet cannot be reached, so the npc never gets there
	result := sim.Run(SimulationScenario{Start: maps.TileCenter(9, 4), Inputs: []SimulationInput{click(0, 11, 1)}, DurationMs: 3000})
	metrics := result.Tracks[0].Metrics()
	assert.Less(t, metrics.ArrivedAtMs, int64(0))
	assert.Greater(t, metrics.RemainingDist, float32(64))
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh)
}

func TestSimulationTargetOutsideBase(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	// A target outside the base is reached by walking to the nearest point of the mesh
	result := sim.Run(SimulationScenario{Start: maps.TileCenter(10, 5), Inputs: []SimulationInput{{Target: v(760, 420)}}, DurationMs: 20000})
	metrics := result.Tracks[0].Metrics()
	assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), metrics.String())
	assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh)
}

func TestSimulationHeadOnInCorridor(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	for _, behavior := range []NpcBehavior{NpcBehaviorReroute, NpcBehaviorWait} {
		t.Run(behavior.Letter(), func(t *testing.T) {
			result := sim.Run(SimulationScenario{
				Start:      maps.TileCenter(4, 8),
				Inputs:     []SimulationInput{click(0, 10, 8)},
				Behavior:   behavior,
				Others:     []SimulationActor{{Name: "npc-2", Start: maps.TileCenter(10, 8), Inputs: []SimulationInput{click(0, 4, 8)}, Behavior: behavior}},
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
	sim := NewSimulation(maps.NewTestMap())

	result := sim.Run(SimulationScenario{
		Start:      maps.TileCenter(2, 6),
		Inputs:     []SimulationInput{click(0, 2, 10)},
		Others:     []SimulationActor{{Name: "npc-2", Start: maps.TileCenter(2, 10), Inputs: []SimulationInput{click(0, 2, 6)}}},
		DurationMs: 20000,
	})

	for _, track := range result.Tracks {
		assertArrived(t, track, 15000)
	}
}

func TestSimulationSharedTarget(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	result := sim.Run(SimulationScenario{
		Start:      maps.TileCenter(9, 8),
		Inputs:     []SimulationInput{click(0, 12, 9)},
		Others:     []SimulationActor{{Name: "npc-2", Start: maps.TileCenter(12, 7), Inputs: []SimulationInput{click(0, 12, 9)}}},
		DurationMs: 20000,
	})

	// Only one of them fits on the target, so the other settles next to it
	var ends []math.Vector
	for _, track := range result.Tracks {
		metrics := track.Metrics()
		assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), "%s: %s", track.Actor.Name, metrics)
		assert.Less(t, metrics.RemainingDist, float32(3*64), "%s ended near the target", track.Actor.Name)
		ends = append(ends, track.Frames[len(track.Frames)-1].Position)
	}
	assert.GreaterOrEqual(t, ends[0].Sub(ends[1]).Len(), float32(avoidanceContactRadius), "they do not end on top of one another")
}

func TestSimulationMixedCrowdStaysOnMesh(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	// Npcs of every behavior criss-crossing the test map through its doors and corridors.
	// Whether they all arrive depends on how they sort themselves out, so only the coarse
	// outcomes are checked.
	others := []SimulationActor{
		{Name: "wait", Start: maps.TileCenter(4, 9), Inputs: []SimulationInput{click(0, 2, 2)}, Behavior: NpcBehaviorWait},
		{Name: "hold", Start: maps.TileCenter(10, 4), Inputs: []SimulationInput{click(0, 3, 7)}, Behavior: NpcBehaviorHold},
		{Name: "shove", Start: maps.TileCenter(12, 10), Inputs: []SimulationInput{click(0, 4, 4)}, Behavior: NpcBehaviorShove},
	}

	start := time.Now()
	result := sim.Run(SimulationScenario{Start: maps.TileCenter(1, 1), Inputs: []SimulationInput{click(0, 12, 9)}, Others: others, DurationMs: 30000})
	t.Logf("simulated %d steps in %s", len(result.Tracks[0].Frames), time.Since(start))

	arrived := 0
	for _, track := range result.Tracks {
		metrics := track.Metrics()
		t.Logf("%s %s", track.Actor.Name, metrics)

		assert.LessOrEqual(t, metrics.MaxOffMeshDist, maxOffMesh, "%s stayed on the mesh", track.Actor.Name)
		if metrics.ArrivedAtMs >= 0 {
			arrived++
		}
	}
	assert.GreaterOrEqual(t, arrived, len(result.Tracks)/2, "most of the crowd arrives")
}
