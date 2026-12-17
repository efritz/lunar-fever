package simulation

import (
	"fmt"
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// FixedScenarios returns the scenarios that are run on the map built by maps.NewTestMap.
// Their positions only mean something on that map.
func FixedScenarios() []Scenario {
	click := func(atMs int64, row, col int) Input {
		return Input{AtMs: atMs, Target: maps.TileCenter(row, col)}
	}

	// A scripted body stands in for the player. Without inputs it stands where it starts.
	player := func(start math.Vector, inputs ...Input) Actor {
		return Actor{Name: "player", Start: start, Inputs: inputs, Scripted: true}
	}
	other := func(behavior npc.Behavior, start math.Vector, inputs ...Input) Actor {
		return Actor{Name: "npc-2", Start: start, Inputs: inputs, Behavior: behavior}
	}

	named := func(name string, behavior npc.Behavior, start math.Vector, inputs ...Input) Actor {
		return Actor{Name: name, Start: start, Inputs: inputs, Behavior: behavior}
	}

	const (
		reroute = npc.BehaviorReroute
		wait    = npc.BehaviorWait
		hold    = npc.BehaviorHold
		shove   = npc.BehaviorShove
	)

	var (
		doorAB         = math.Vector{X: 384, Y: 224} // doorway between rooms A and B
		gapC           = math.Vector{X: 448, Y: 768} // middle of the two-tile gap past the wall stub in room C
		corridorMiddle = maps.TileCenter(7, 8)       // straight corridor from room B to room C
		bendMiddle     = maps.TileCenter(7, 2)       // corridor from room A to room C
	)

	return []Scenario{
		{Name: "door-oblique", Start: maps.TileCenter(1, 5), Inputs: []Input{click(0, 5, 6)}, DurationMs: 20000},
		{Name: "door-along-wall", Start: maps.TileCenter(5, 5), Inputs: []Input{click(0, 1, 6)}, DurationMs: 20000},
		{Name: "corridor", Start: maps.TileCenter(1, 10), Inputs: []Input{click(0, 12, 4)}, DurationMs: 30000},
		{Name: "corridor-bend", Start: maps.TileCenter(4, 1), Inputs: []Input{click(0, 12, 3)}, DurationMs: 30000},
		{Name: "wall-end-room-c", Start: maps.TileCenter(9, 6), Inputs: []Input{click(0, 9, 7)}, DurationMs: 20000},
		{Name: "wall-end-room-a", Start: maps.TileCenter(2, 1), Inputs: []Input{click(0, 3, 1)}, DurationMs: 20000},
		{Name: "unreachable", Start: maps.TileCenter(9, 4), Inputs: []Input{click(0, 11, 1)}, DurationMs: 5000},
		{Name: "door-reverse", Start: maps.TileCenter(5, 6), Inputs: []Input{click(0, 1, 5)}, DurationMs: 20000},
		{Name: "corridor-reverse", Start: maps.TileCenter(12, 4), Inputs: []Input{click(0, 1, 10)}, DurationMs: 30000},
		{Name: "bend-reverse", Start: maps.TileCenter(12, 3), Inputs: []Input{click(0, 4, 1)}, DurationMs: 30000},
		{Name: "click-in-wall", Start: maps.TileCenter(4, 7), Inputs: []Input{{Target: math.Vector{X: 386, Y: 100}}}, DurationMs: 20000},
		{Name: "click-outside", Start: maps.TileCenter(10, 5), Inputs: []Input{{Target: math.Vector{X: 760, Y: 420}}}, DurationMs: 20000},
		{Name: "retarget", Start: maps.TileCenter(1, 1), Inputs: []Input{click(0, 5, 10), click(2500, 12, 10)}, DurationMs: 40000},

		// Open room: there is space to walk around the other body
		{
			Name: "room-standing", Start: maps.TileCenter(1, 6), Inputs: []Input{click(0, 5, 10)}, DurationMs: 20000,
			Others: []Actor{player(maps.TileCenter(3, 8))},
		},
		{
			Name: "room-oncoming", Start: maps.TileCenter(2, 6), Inputs: []Input{click(0, 2, 10)}, DurationMs: 20000,
			Others: []Actor{player(maps.TileCenter(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-crossing", Start: maps.TileCenter(1, 8), Inputs: []Input{click(0, 5, 8)}, DurationMs: 20000,
			Others: []Actor{player(maps.TileCenter(3, 6), click(600, 3, 10))},
		},
		{
			Name: "room-head-on", Start: maps.TileCenter(2, 6), Inputs: []Input{click(0, 2, 10)}, DurationMs: 20000,
			Others: []Actor{other(reroute, maps.TileCenter(2, 10), click(0, 2, 6))},
		},
		{
			Name: "shared-target", Start: maps.TileCenter(9, 8), Inputs: []Input{click(0, 12, 9)}, DurationMs: 20000,
			Others: []Actor{other(reroute, maps.TileCenter(12, 7), click(0, 12, 9))},
		},

		// The same encounters for npcs that do not step around other bodies
		{
			Name: "room-standing-hold", Start: maps.TileCenter(1, 6), Inputs: []Input{click(0, 5, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []Actor{player(maps.TileCenter(3, 8))},
		},
		{
			Name: "room-standing-shove", Start: maps.TileCenter(1, 6), Inputs: []Input{click(0, 5, 10)}, DurationMs: 20000,
			Behavior: shove,
			Others:   []Actor{player(maps.TileCenter(3, 8))},
		},
		{
			Name: "room-head-on-hold", Start: maps.TileCenter(2, 6), Inputs: []Input{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []Actor{other(reroute, maps.TileCenter(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-head-on-holds", Start: maps.TileCenter(2, 6), Inputs: []Input{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []Actor{other(hold, maps.TileCenter(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-head-on-shove", Start: maps.TileCenter(2, 6), Inputs: []Input{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: shove,
			Others:   []Actor{other(reroute, maps.TileCenter(2, 10), click(0, 2, 6))},
		},

		// Two-tile gap: there is space to pass only if the other body is against a wall
		{
			Name: "gap-standing", Start: maps.TileCenter(9, 5), Inputs: []Input{click(0, 9, 8)}, DurationMs: 30000,
			Others: []Actor{player(gapC)},
		},

		// Doorway and one-tile corridor: there is no space to pass, but there is another way around
		{
			Name: "doorway-standing", Start: maps.TileCenter(3, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 40000,
			Others: []Actor{player(doorAB)},
		},
		{
			Name: "corridor-standing", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{player(corridorMiddle)},
		},
		{
			Name: "corridor-oncoming", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{player(maps.TileCenter(10, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-head-on", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{other(reroute, maps.TileCenter(10, 8), click(0, 4, 8))},
		},

		// The same encounters for npcs that wait for the body in their way to move
		{
			Name: "gap-standing-wait", Start: maps.TileCenter(9, 5), Inputs: []Input{click(0, 9, 8)}, DurationMs: 30000,
			Behavior: wait,
			Others:   []Actor{player(gapC)},
		},
		{
			Name: "doorway-standing-wait", Start: maps.TileCenter(3, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []Actor{player(doorAB)},
		},
		{
			Name: "corridor-standing-wait", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []Actor{player(corridorMiddle)},
		},
		{
			Name: "corridor-head-on-wait", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []Actor{other(wait, maps.TileCenter(10, 8), click(0, 4, 8))},
		},

		// Several npcs sent to the same place: only one of them fits there
		{
			Name: "gather", Start: maps.TileCenter(1, 6), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{
				named("npc-2", reroute, maps.TileCenter(2, 9), click(0, 12, 4)),
				named("npc-3", wait, maps.TileCenter(4, 1), click(0, 10, 8)),
				named("npc-4", reroute, maps.TileCenter(12, 4), click(0, 10, 8)),
				named("npc-5", hold, maps.TileCenter(9, 10), click(0, 10, 8)),
				named("npc-6", shove, maps.TileCenter(4, 7), click(0, 10, 8)),
			},
		},
		{
			Name: "gather-occupied", Start: maps.TileCenter(1, 6), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{player(maps.TileCenter(10, 8)), named("npc-2", reroute, maps.TileCenter(12, 4), click(0, 10, 8))},
		},

		// Npcs that do not give way, at a doorway that only one of them fits through
		{
			Name: "door-shove-pair", Start: maps.TileCenter(2, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []Actor{other(shove, maps.TileCenter(4, 3), click(0, 3, 9))},
		},
		{
			Name: "door-shove-head-on", Start: maps.TileCenter(3, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []Actor{other(shove, maps.TileCenter(3, 8), click(0, 3, 3))},
		},
		{
			Name: "door-shove-hold", Start: maps.TileCenter(3, 3), Inputs: []Input{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []Actor{other(hold, maps.TileCenter(3, 8), click(0, 3, 3))},
		},
		{
			Name: "corridor-shove-hold", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: shove,
			Others:   []Actor{other(hold, maps.TileCenter(10, 8), click(0, 4, 8))},
		},

		// Npcs that meet inside a corridor: both were sent off while standing in it
		{
			Name: "corridor-inside", Start: maps.TileCenter(6, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{other(reroute, maps.TileCenter(8, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-inside-wait", Start: maps.TileCenter(6, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []Actor{other(wait, maps.TileCenter(8, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-inside-shove", Start: maps.TileCenter(6, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{other(shove, maps.TileCenter(8, 8), click(0, 2, 10))},
		},
		{
			Name: "corridor-inside-queue", Start: maps.TileCenter(7, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{
				named("npc-2", shove, maps.TileCenter(8, 8), click(0, 2, 10)),
				named("npc-3", wait, maps.TileCenter(6, 8), click(0, 10, 8)),
			},
		},

		// A stream of npcs through a corridor one way, and one npc waiting to go the other
		{
			Name: "corridor-stream", Start: maps.TileCenter(10, 10), Inputs: []Input{click(3000, 4, 8)}, DurationMs: 60000,
			Others: []Actor{
				named("npc-2", reroute, maps.TileCenter(4, 8), click(0, 12, 4)),
				named("npc-3", reroute, maps.TileCenter(4, 7), click(1500, 12, 4)),
				named("npc-4", reroute, maps.TileCenter(4, 9), click(3000, 12, 4)),
				named("npc-5", reroute, maps.TileCenter(3, 8), click(4500, 12, 4)),
				named("npc-6", reroute, maps.TileCenter(3, 7), click(6000, 12, 4)),
				named("npc-7", reroute, maps.TileCenter(3, 9), click(7500, 12, 4)),
				named("npc-8", reroute, maps.TileCenter(2, 8), click(9000, 12, 4)),
				named("npc-9", reroute, maps.TileCenter(2, 7), click(10500, 12, 4)),
				named("npc-10", reroute, maps.TileCenter(2, 9), click(12000, 12, 4)),
				named("npc-11", reroute, maps.TileCenter(1, 8), click(13500, 12, 4)),
				named("npc-12", reroute, maps.TileCenter(1, 7), click(15000, 12, 4)),
				named("npc-13", reroute, maps.TileCenter(1, 9), click(16500, 12, 4)),
			},
		},

		// Both corridors blocked: there is no way through at all
		{
			Name: "corridors-blocked", Start: maps.TileCenter(4, 8), Inputs: []Input{click(0, 10, 8)}, DurationMs: 40000,
			Others: []Actor{player(corridorMiddle), player(bendMiddle)},
		},
	}
}

// RandomScenarios walks between random pairs of navigation mesh triangles. Some pairs may be
// unreachable from one another, in which case the npc is expected to stay where it is.
//
// Each scenario can be shared with a crowd of other npcs doing the same. The scenario's own
// npc walks between the same points whatever the size of the crowd, so the same scenario run
// with and without one shows what the crowd cost it.
func RandomScenarios(sim *Simulation, count int, seed int64, crowd int, mixed bool) []Scenario {
	// Only walk between points the collider fits at; slivers of mesh can be closer to a wall
	// at their center than the collider is wide. And none where a scientist has no air to
	// breathe (the surface, a room that is open to it), since it falls before it arrives.
	var centroids []math.Vector
	for _, centroid := range sim.MeshCentroids() {
		if sim.IsClear(centroid) && sim.breathable(centroid) {
			centroids = append(centroids, centroid)
		}
	}
	rng := rand.New(rand.NewSource(seed))
	crowdRng := rand.New(rand.NewSource(seed + 1))

	var scenarios []Scenario
	for i := range count {
		scenario := Scenario{
			Name:       fmt.Sprintf("random-%02d", i+1),
			Start:      centroids[rng.Intn(len(centroids))],
			Inputs:     []Input{{Target: centroids[rng.Intn(len(centroids))]}},
			DurationMs: 60000,
		}

		starts := []math.Vector{scenario.Start}
		for j := range crowd {
			start, ok := separatedPoint(crowdRng, centroids, starts)
			if !ok {
				break
			}
			starts = append(starts, start)

			// Every other npc reroutes, as on the default map
			behavior := npc.BehaviorReroute
			if mixed {
				behavior = []npc.Behavior{
					npc.BehaviorReroute, npc.BehaviorWait, npc.BehaviorReroute,
					npc.BehaviorHold, npc.BehaviorReroute, npc.BehaviorShove,
				}[j%6]
			}

			scenario.Others = append(scenario.Others, Actor{
				Name:     fmt.Sprintf("npc-%d", j+2),
				Start:    start,
				Inputs:   []Input{{Target: centroids[crowdRng.Intn(len(centroids))]}},
				Behavior: behavior,
			})
		}

		scenarios = append(scenarios, scenario)
	}

	return scenarios
}

// separatedPoint picks a random point far enough from the given points that a body placed
// there would not overlap a body placed at any of them.
func separatedPoint(rng *rand.Rand, candidates, taken []math.Vector) (math.Vector, bool) {
	const minSeparation = 60

	for range 100 {
		candidate := candidates[rng.Intn(len(candidates))]

		separated := true
		for _, point := range taken {
			separated = separated && candidate.Sub(point).Len() >= minSeparation
		}
		if separated {
			return candidate, true
		}
	}

	return math.Vector{}, false
}
