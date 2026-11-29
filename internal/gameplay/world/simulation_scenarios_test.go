package world

import (
	"sort"
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFixedScenarios runs every fixed scenario and checks what must hold however npcs come
// to be steered: none touches a wall, one with the base to itself stays on the mesh, and the
// only ones that do not get where they were sent are those with no way there.
func TestFixedScenarios(t *testing.T) {
	if testing.Short() {
		t.Skip("runs several minutes of simulated time")
	}

	// These npcs cannot arrive. One is sent into a sealed closet. The others wait or hold
	// behind a body that never moves, or find every way to their target blocked.
	stranded := []string{
		"corridor-standing-wait",
		"corridors-blocked",
		"doorway-standing-wait",
		"gap-standing-wait",
		"room-head-on-holds",
		"room-standing-hold",
		"unreachable",
	}

	sim := NewSimulation(maps.NewTestMap())

	var summary SimulationSummary
	var notArrived []string
	for _, scenario := range FixedScenarios() {
		result := sim.Run(scenario)
		summary.Add(result)

		for i, track := range result.Tracks {
			metrics := track.Metrics()

			if !track.Actor.Scripted {
				assert.Empty(t, metrics.ContactFrames, "%s: %s touched an obstacle", scenario.Name, track.Actor.Name)

				// Another body can push an npc off the mesh, but nothing else should
				if len(scenario.Others) == 0 {
					assert.Zero(t, metrics.OffMeshFrames, "%s: %s left the mesh", scenario.Name, track.Actor.Name)
				}
			}
			if i == 0 && metrics.ArrivedAtMs < 0 {
				notArrived = append(notArrived, scenario.Name)
			}
		}
	}

	sort.Strings(notArrived)
	assert.Equal(t, stranded, notArrived)

	assert.Equal(t, len(FixedScenarios()), summary.Scenarios)
	assert.Equal(t, summary.Scenarios-len(stranded), summary.Arrived)
	assert.Zero(t, summary.ObstacleContactFrames)
}

func TestFixedScenariosHaveDistinctNames(t *testing.T) {
	seen := map[string]struct{}{}
	for _, scenario := range FixedScenarios() {
		_, dup := seen[scenario.Name]
		assert.False(t, dup, "%s is defined twice", scenario.Name)
		seen[scenario.Name] = struct{}{}

		assert.NotEmpty(t, scenario.Inputs, "%s sends its npc nowhere", scenario.Name)
		assert.Positive(t, scenario.DurationMs)
	}
}

// A scenario plays out the same way whatever was run on the simulation before it.
func TestSimulationRunsAreRepeatable(t *testing.T) {
	scenarios := map[string]SimulationScenario{}
	for _, scenario := range FixedScenarios() {
		scenarios[scenario.Name] = scenario
	}
	headOn, ok := scenarios["corridor-head-on"]
	require.True(t, ok)
	other, ok := scenarios["room-crossing"]
	require.True(t, ok)

	positions := func(result SimulationResult) (positions [][2]float32) {
		for _, track := range result.Tracks {
			for _, frame := range track.Frames {
				positions = append(positions, [2]float32{frame.Position.X, frame.Position.Y})
			}
		}
		return positions
	}

	sim := NewSimulation(maps.NewTestMap())
	first := positions(sim.Run(headOn))
	sim.Run(other)
	again := positions(sim.Run(headOn))
	fresh := positions(NewSimulation(maps.NewTestMap()).Run(headOn))

	assert.Equal(t, first, again, "after another scenario")
	assert.Equal(t, first, fresh, "on a new simulation")
}

func TestRandomScenarios(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	scenarios := RandomScenarios(sim, 5, 7, 3, true)
	require.Len(t, scenarios, 5)
	assert.Equal(t, scenarios, RandomScenarios(sim, 5, 7, 3, true), "the same seed gives the same scenarios")
	assert.NotEqual(t, scenarios, RandomScenarios(sim, 5, 8, 3, true))

	for _, scenario := range scenarios {
		require.Len(t, scenario.Others, 3)
		assert.True(t, sim.IsClear(scenario.Start))

		// Nobody starts on top of anybody else
		starts := []SimulationActor{{Start: scenario.Start}}
		starts = append(starts, scenario.Others...)
		for i, a := range starts {
			for _, b := range starts[i+1:] {
				assert.GreaterOrEqual(t, a.Start.Sub(b.Start).Len(), float32(60))
			}
		}
	}

	// The scenario's own npc walks between the same points whatever the size of the crowd
	alone := RandomScenarios(sim, 5, 7, 0, false)
	for i := range scenarios {
		assert.Empty(t, alone[i].Others)
		assert.Equal(t, scenarios[i].Start, alone[i].Start)
		assert.Equal(t, scenarios[i].Inputs, alone[i].Inputs)
	}

	// Without a mix every other npc reroutes
	for _, scenario := range RandomScenarios(sim, 2, 7, 6, false) {
		for _, other := range scenario.Others {
			assert.Equal(t, NpcBehaviorReroute, other.Behavior)
		}
	}
}

func TestSimulationSummary(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	var summary SimulationSummary
	assert.Zero(t, summary.MeanArrivalMs())

	arrives := SimulationScenario{Name: "arrives", Start: maps.TileCenter(1, 1), Inputs: []SimulationInput{click(0, 1, 4)}, DurationMs: 10000}
	stranded := SimulationScenario{Name: "stranded", Start: maps.TileCenter(9, 4), Inputs: []SimulationInput{click(0, 11, 1)}, DurationMs: 2000}

	first := sim.Run(arrives)
	summary.Add(first)
	second := sim.Run(stranded)
	summary.Add(second)

	arrivedAtMs := first.Tracks[0].Metrics().ArrivedAtMs
	require.Positive(t, arrivedAtMs)

	assert.Equal(t, 2, summary.Scenarios)
	assert.Equal(t, 1, summary.Arrived)
	assert.Equal(t, arrivedAtMs, summary.MeanArrivalMs())
	assert.Equal(t, 2, summary.Npcs)
	assert.Equal(t, 1, summary.NpcsArrived)
	assert.Zero(t, summary.ObstacleContactFrames)
	assert.Zero(t, summary.BlockedConfined+summary.BlockedOpen, "an npc with no way to its target is not blocked by a body")
	assert.Equal(t, len(first.Tracks[0].Frames)+len(second.Tracks[0].Frames), summary.Steps)

	assert.Contains(t, summary.String(), "2 scenarios, 1 arrived")
	assert.Contains(t, summary.String(), "2 npcs, 1 arrived, 0 obstacle contact frames")
}

// A scripted body stands in for the player and is left out of what the npcs are counted by.
func TestSimulationSummaryLeavesOutScriptedBodies(t *testing.T) {
	sim := NewSimulation(maps.NewTestMap())

	var summary SimulationSummary
	summary.Add(sim.Run(SimulationScenario{
		Name: "watched", Start: maps.TileCenter(1, 1), Inputs: []SimulationInput{click(0, 1, 3)}, DurationMs: 5000,
		Others: []SimulationActor{{Name: "player", Start: maps.TileCenter(4, 4), Scripted: true}},
	}))

	assert.Equal(t, 1, summary.Npcs)
}
