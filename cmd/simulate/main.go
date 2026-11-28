// Command simulate runs scripted npc movement scenarios against the gameplay update
// systems without opening a window, and writes PNG images of each run for inspection.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/profiling"
	"github.com/efritz/lunar-fever/internal/gameplay"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

func main() {
	outDir := flag.String("out", filepath.Join(os.TempDir(), "lunar-fever-simulation"), "directory to write images to")
	only := flag.String("scenario", "", "run only the scenario with this name")
	closeups := flag.Int("closeups", 3, "maximum number of contact closeups per scenario")
	mapPath := flag.String("map", "", "tile map file to simulate instead of the built-in test map, or \"default\" for the game's default map (random scenarios only)")
	random := flag.Int("random", 0, "number of additional scenarios between random points of the navigation mesh")
	seed := flag.Int64("seed", 1, "seed for random scenarios")
	crowd := flag.Int("crowd", 0, "number of additional npcs walking between random points in each random scenario")
	mixed := flag.Bool("mixed", false, "give the npcs of each random scenario a mix of behaviors instead of having them all reroute")
	removeArrived := flag.Bool("remove-arrived", false, "take each npc of a random scenario off the map once it has nowhere left to go")
	fixed := flag.Bool("fixed", true, "run the fixed scenarios on the built-in test map")
	walk := flag.String("walk", "", "run a single walk between two world positions, given as x1,y1:x2,y2")
	trace := flag.Int("trace", 0, "print where every body is at intervals of this many milliseconds")
	cpuProfile := flag.String("cpuprofile", "", "file to write a cpu profile of the run to")
	memProfile := flag.String("memprofile", "", "file to write an allocation profile of the run to")
	telemetry := flag.Bool("telemetry", false, "print how much time each system took once the run is over")
	flag.Parse()

	// Profiling covers the whole run, including building the navigation mesh
	profiler, err := profiling.Start(profiling.Options{CPUProfile: *cpuProfile, MemProfile: *memProfile, Telemetry: *telemetry})
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := profiler.Stop(); err != nil {
			panic(err)
		}
	}()

	if err := os.MkdirAll(*outDir, 0755); err != nil {
		panic(err)
	}

	tileMap := gameplay.NewSimulationTestMap()
	if *mapPath == "default" {
		tileMap = gameplay.NewDefaultTileMap()
	} else if *mapPath != "" {
		f, err := os.Open(*mapPath)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		if tileMap, err = maps.ReadTileMap(f); err != nil {
			panic(err)
		}
	}

	sim := gameplay.NewSimulation(tileMap)

	scenarios := scenarios()
	if *mapPath != "" || !*fixed {
		scenarios = nil
	}
	for _, scenario := range randomScenarios(sim, *random, *seed, *crowd, *mixed) {
		scenario.RemoveArrived = *removeArrived
		scenarios = append(scenarios, scenario)
	}

	if *walk != "" {
		var from, to math.Vector
		if _, err := fmt.Sscanf(*walk, "%f,%f:%f,%f", &from.X, &from.Y, &to.X, &to.Y); err != nil {
			panic("walk must look like x1,y1:x2,y2: " + err.Error())
		}

		scenarios = []gameplay.SimulationScenario{{
			Name:       "walk",
			Start:      from,
			Inputs:     []gameplay.SimulationInput{{Target: to}},
			DurationMs: 60000,
		}}
	}

	overview := gameplay.SimulationView{
		MaxX:         float32(tileMap.Width() * maps.TileSize),
		MaxY:         float32(tileMap.Height() * maps.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
	}

	totalContactFrames, totalBodyContactFrames, totalStuckMs, arrived, ran := 0, 0, int64(0), 0, 0
	npcs, npcsArrived, totalArrivalMs := 0, 0, int64(0)
	blockedConfined, blockedOpen := 0, 0
	totalSteps := 0
	blocks, queued := map[gameplay.SimulationBlock]int{}, map[gameplay.SimulationBlock]int{}
	for _, scenario := range scenarios {
		if *only != "" && scenario.Name != *only {
			continue
		}

		result := sim.Run(scenario)
		totalSteps += len(result.Tracks[0].Frames)

		if *trace > 0 {
			for i := 0; i < len(result.Tracks[0].Frames); i += *trace / int(gameplay.SimulationStepMs) {
				for _, track := range result.Tracks {
					frame := track.Frames[i]
					fmt.Printf("%6dms %-6s at %4.0f,%4.0f speed %.3f blocked %5dms avoiding %d waypoints %v\n", frame.TimeMs, track.Actor.Name, frame.Position.X, frame.Position.Y, frame.Speed, frame.BlockedMs, frame.Avoiding, frame.Waypoints)
				}
			}
		}
		metrics := result.Tracks[0].Metrics()

		ran++
		if metrics.ArrivedAtMs >= 0 {
			arrived++
			totalArrivalMs += metrics.ArrivedAtMs
		}

		// Label elapsed time along the trajectories when there is more than one to compare
		view := overview
		if len(result.Tracks) > 1 {
			view.LabelEveryMs = 1000
		}

		path := filepath.Join(*outDir, scenario.Name+".png")
		if err := gameplay.RenderSimulation(path, sim, result, view, scenario.Name, metrics.String()); err != nil {
			panic(err)
		}

		for i, track := range result.Tracks {
			metrics := track.Metrics()

			name := ""
			if i == 0 {
				name = scenario.Name
			}

			// The totals describe how the npcs behave, so they leave out scripted bodies
			if track.Actor.Scripted {
				fmt.Printf("%-22s %-8s %s\n", name, track.Actor.Name, metrics.ScriptedString())
				continue
			}
			fmt.Printf("%-22s %-8s %s\n", name, track.Actor.Name, metrics)

			// An npc that set out and did not arrive was stopped by another body. Where it
			// ended up says whether there was space to go around. One with nowhere to go may
			// still have moved, to get out of the way of another.
			if metrics.ArrivedAtMs < 0 && metrics.DistanceTraveled > 1 && track.EndBlock != gameplay.SimulationBlockNone {
				if track.EndClearance < 32 {
					blockedConfined++
				} else {
					blockedOpen++
				}

				blocks[track.EndBlock]++
				if track.EndQueueDepth > 0 {
					queued[track.EndBlock]++
				}
			}

			npcs++
			if metrics.ArrivedAtMs >= 0 {
				npcsArrived++
			}
			for _, count := range metrics.ContactFrames {
				totalContactFrames += count
			}
			for _, count := range metrics.BodyContactFrames {
				totalBodyContactFrames += count
			}
			totalStuckMs += metrics.StuckMs

			for j, episode := range track.ContactEpisodes() {
				if j >= *closeups {
					break
				}

				view := gameplay.SimulationView{
					MinX:         episode.Center.X - 110,
					MinY:         episode.Center.Y - 110,
					MaxX:         episode.Center.X + 110,
					MaxY:         episode.Center.Y + 110,
					Scale:        4,
					GhostEveryMs: 100,
					FromMs:       episode.FromMs - 500,
					ToMs:         min(episode.ToMs, episode.FromMs+1500) + 300,
				}
				if len(result.Tracks) > 1 {
					view.LabelEveryMs = 500
				}

				prefix := scenario.Name
				if i > 0 {
					prefix += "-" + track.Actor.Name
				}

				title := fmt.Sprintf("%s: %s contact %d", scenario.Name, track.Actor.Name, j+1)
				subtitle := fmt.Sprintf("touching from %dms to %dms", episode.FromMs, episode.ToMs)
				path := filepath.Join(*outDir, fmt.Sprintf("%s-contact-%d.png", prefix, j+1))
				if err := gameplay.RenderSimulation(path, sim, result, view, title, subtitle); err != nil {
					panic(err)
				}
			}
		}
	}

	meanArrivalMs := int64(0)
	if arrived > 0 {
		meanArrivalMs = totalArrivalMs / int64(arrived)
	}

	// The first line follows each scenario's own npc, and the second every npc
	fmt.Printf("%d scenarios, %d arrived after %dms on average\n", ran, arrived, meanArrivalMs)
	fmt.Printf(
		"%d npcs, %d arrived, %d obstacle contact frames, %d body contact frames, %dms stuck in total\n",
		npcs, npcsArrived, totalContactFrames, totalBodyContactFrames, totalStuckMs,
	)
	fmt.Printf("%d npcs ended blocked within 32 units of an obstacle, %d ended blocked in the open\n", blockedConfined, blockedOpen)
	fmt.Printf(
		"of those: %d behind an idle body (%d queued), %d deadlocked (%d queued), %d behind a busy body (%d queued), %d still moving\n",
		blocks[gameplay.SimulationBlockIdle], queued[gameplay.SimulationBlockIdle],
		blocks[gameplay.SimulationBlockDeadlock], queued[gameplay.SimulationBlockDeadlock],
		blocks[gameplay.SimulationBlockBusy], queued[gameplay.SimulationBlockBusy],
		blocks[gameplay.SimulationBlockMoving],
	)
	fmt.Printf("%d update steps\n", totalSteps)
	fmt.Println("images written to", *outDir)
}

// tile returns the world position of the center of a tile.
func tile(row, col int) math.Vector {
	return math.Vector{X: float32(col*maps.TileSize + maps.TileSize/2), Y: float32(row*maps.TileSize + maps.TileSize/2)}
}

func scenarios() []gameplay.SimulationScenario {
	click := func(atMs int64, row, col int) gameplay.SimulationInput {
		return gameplay.SimulationInput{AtMs: atMs, Target: tile(row, col)}
	}

	// A scripted body stands in for the player. Without inputs it stands where it starts.
	player := func(start math.Vector, inputs ...gameplay.SimulationInput) gameplay.SimulationActor {
		return gameplay.SimulationActor{Name: "player", Start: start, Inputs: inputs, Scripted: true}
	}
	npc := func(behavior gameplay.NpcBehavior, start math.Vector, inputs ...gameplay.SimulationInput) gameplay.SimulationActor {
		return gameplay.SimulationActor{Name: "npc-2", Start: start, Inputs: inputs, Behavior: behavior}
	}

	named := func(name string, behavior gameplay.NpcBehavior, start math.Vector, inputs ...gameplay.SimulationInput) gameplay.SimulationActor {
		return gameplay.SimulationActor{Name: name, Start: start, Inputs: inputs, Behavior: behavior}
	}

	const (
		reroute = gameplay.NpcBehaviorReroute
		wait    = gameplay.NpcBehaviorWait
		hold    = gameplay.NpcBehaviorHold
		shove   = gameplay.NpcBehaviorShove
	)

	var (
		doorAB         = math.Vector{X: 384, Y: 224} // doorway between rooms A and B
		gapC           = math.Vector{X: 448, Y: 768} // middle of the two-tile gap past the wall stub in room C
		corridorMiddle = tile(7, 8)                  // straight corridor from room B to room C
		bendMiddle     = tile(7, 2)                  // corridor from room A to room C
	)

	return []gameplay.SimulationScenario{
		{Name: "door-oblique", Start: tile(1, 5), Inputs: []gameplay.SimulationInput{click(0, 5, 6)}, DurationMs: 20000},
		{Name: "door-along-wall", Start: tile(5, 5), Inputs: []gameplay.SimulationInput{click(0, 1, 6)}, DurationMs: 20000},
		{Name: "corridor", Start: tile(1, 10), Inputs: []gameplay.SimulationInput{click(0, 12, 4)}, DurationMs: 30000},
		{Name: "corridor-bend", Start: tile(4, 1), Inputs: []gameplay.SimulationInput{click(0, 12, 3)}, DurationMs: 30000},
		{Name: "wall-end-room-c", Start: tile(9, 6), Inputs: []gameplay.SimulationInput{click(0, 9, 7)}, DurationMs: 20000},
		{Name: "wall-end-room-a", Start: tile(2, 1), Inputs: []gameplay.SimulationInput{click(0, 3, 1)}, DurationMs: 20000},
		{Name: "unreachable", Start: tile(9, 4), Inputs: []gameplay.SimulationInput{click(0, 11, 1)}, DurationMs: 5000},
		{Name: "door-reverse", Start: tile(5, 6), Inputs: []gameplay.SimulationInput{click(0, 1, 5)}, DurationMs: 20000},
		{Name: "corridor-reverse", Start: tile(12, 4), Inputs: []gameplay.SimulationInput{click(0, 1, 10)}, DurationMs: 30000},
		{Name: "bend-reverse", Start: tile(12, 3), Inputs: []gameplay.SimulationInput{click(0, 4, 1)}, DurationMs: 30000},
		{Name: "click-in-wall", Start: tile(4, 7), Inputs: []gameplay.SimulationInput{{Target: math.Vector{X: 386, Y: 100}}}, DurationMs: 20000},
		{Name: "click-outside", Start: tile(10, 5), Inputs: []gameplay.SimulationInput{{Target: math.Vector{X: 760, Y: 420}}}, DurationMs: 20000},
		{Name: "retarget", Start: tile(1, 1), Inputs: []gameplay.SimulationInput{click(0, 5, 10), click(2500, 12, 10)}, DurationMs: 40000},

		// Open room: there is space to walk around the other body
		{
			Name: "room-standing", Start: tile(1, 6), Inputs: []gameplay.SimulationInput{click(0, 5, 10)}, DurationMs: 20000,
			Others: []gameplay.SimulationActor{player(tile(3, 8))},
		},
		{
			Name: "room-oncoming", Start: tile(2, 6), Inputs: []gameplay.SimulationInput{click(0, 2, 10)}, DurationMs: 20000,
			Others: []gameplay.SimulationActor{player(tile(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-crossing", Start: tile(1, 8), Inputs: []gameplay.SimulationInput{click(0, 5, 8)}, DurationMs: 20000,
			Others: []gameplay.SimulationActor{player(tile(3, 6), click(600, 3, 10))},
		},
		{
			Name: "room-head-on", Start: tile(2, 6), Inputs: []gameplay.SimulationInput{click(0, 2, 10)}, DurationMs: 20000,
			Others: []gameplay.SimulationActor{npc(reroute, tile(2, 10), click(0, 2, 6))},
		},
		{
			Name: "shared-target", Start: tile(9, 8), Inputs: []gameplay.SimulationInput{click(0, 12, 9)}, DurationMs: 20000,
			Others: []gameplay.SimulationActor{npc(reroute, tile(12, 7), click(0, 12, 9))},
		},

		// The same encounters for npcs that do not step around other bodies
		{
			Name: "room-standing-hold", Start: tile(1, 6), Inputs: []gameplay.SimulationInput{click(0, 5, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []gameplay.SimulationActor{player(tile(3, 8))},
		},
		{
			Name: "room-standing-shove", Start: tile(1, 6), Inputs: []gameplay.SimulationInput{click(0, 5, 10)}, DurationMs: 20000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{player(tile(3, 8))},
		},
		{
			Name: "room-head-on-hold", Start: tile(2, 6), Inputs: []gameplay.SimulationInput{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []gameplay.SimulationActor{npc(reroute, tile(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-head-on-holds", Start: tile(2, 6), Inputs: []gameplay.SimulationInput{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: hold,
			Others:   []gameplay.SimulationActor{npc(hold, tile(2, 10), click(0, 2, 6))},
		},
		{
			Name: "room-head-on-shove", Start: tile(2, 6), Inputs: []gameplay.SimulationInput{click(0, 2, 10)}, DurationMs: 20000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{npc(reroute, tile(2, 10), click(0, 2, 6))},
		},

		// Two-tile gap: there is space to pass only if the other body is against a wall
		{
			Name: "gap-standing", Start: tile(9, 5), Inputs: []gameplay.SimulationInput{click(0, 9, 8)}, DurationMs: 30000,
			Others: []gameplay.SimulationActor{player(gapC)},
		},

		// Doorway and one-tile corridor: there is no space to pass, but there is another way around
		{
			Name: "doorway-standing", Start: tile(3, 3), Inputs: []gameplay.SimulationInput{click(0, 3, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{player(doorAB)},
		},
		{
			Name: "corridor-standing", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{player(corridorMiddle)},
		},
		{
			Name: "corridor-oncoming", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{player(tile(10, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-head-on", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{npc(reroute, tile(10, 8), click(0, 4, 8))},
		},

		// The same encounters for npcs that wait for the body in their way to move
		{
			Name: "gap-standing-wait", Start: tile(9, 5), Inputs: []gameplay.SimulationInput{click(0, 9, 8)}, DurationMs: 30000,
			Behavior: wait,
			Others:   []gameplay.SimulationActor{player(gapC)},
		},
		{
			Name: "doorway-standing-wait", Start: tile(3, 3), Inputs: []gameplay.SimulationInput{click(0, 3, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []gameplay.SimulationActor{player(doorAB)},
		},
		{
			Name: "corridor-standing-wait", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []gameplay.SimulationActor{player(corridorMiddle)},
		},
		{
			Name: "corridor-head-on-wait", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []gameplay.SimulationActor{npc(wait, tile(10, 8), click(0, 4, 8))},
		},

		// Several npcs sent to the same place: only one of them fits there
		{
			Name: "gather", Start: tile(1, 6), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{
				named("npc-2", reroute, tile(2, 9), click(0, 10, 8)),
				named("npc-3", wait, tile(4, 1), click(0, 10, 8)),
				named("npc-4", reroute, tile(12, 4), click(0, 10, 8)),
				named("npc-5", hold, tile(9, 10), click(0, 10, 8)),
				named("npc-6", shove, tile(4, 7), click(0, 10, 8)),
			},
		},
		{
			Name: "gather-occupied", Start: tile(1, 6), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{player(tile(10, 8)), named("npc-2", reroute, tile(12, 4), click(0, 10, 8))},
		},

		// Npcs that do not give way, at a doorway that only one of them fits through
		{
			Name: "door-shove-pair", Start: tile(2, 3), Inputs: []gameplay.SimulationInput{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{npc(shove, tile(4, 3), click(0, 3, 9))},
		},
		{
			Name: "door-shove-head-on", Start: tile(3, 3), Inputs: []gameplay.SimulationInput{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{npc(shove, tile(3, 8), click(0, 3, 3))},
		},
		{
			Name: "door-shove-hold", Start: tile(3, 3), Inputs: []gameplay.SimulationInput{click(0, 3, 8)}, DurationMs: 30000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{npc(hold, tile(3, 8), click(0, 3, 3))},
		},
		{
			Name: "corridor-shove-hold", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: shove,
			Others:   []gameplay.SimulationActor{npc(hold, tile(10, 8), click(0, 4, 8))},
		},

		// Npcs that meet inside a corridor: both were sent off while standing in it
		{
			Name: "corridor-inside", Start: tile(6, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{npc(reroute, tile(8, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-inside-wait", Start: tile(6, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Behavior: wait,
			Others:   []gameplay.SimulationActor{npc(wait, tile(8, 8), click(0, 4, 8))},
		},
		{
			Name: "corridor-inside-shove", Start: tile(6, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{npc(shove, tile(8, 8), click(0, 2, 10))},
		},
		{
			Name: "corridor-inside-queue", Start: tile(7, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{
				named("npc-2", shove, tile(8, 8), click(0, 2, 10)),
				named("npc-3", wait, tile(6, 8), click(0, 10, 8)),
			},
		},

		// Both corridors blocked: there is no way through at all
		{
			Name: "corridors-blocked", Start: tile(4, 8), Inputs: []gameplay.SimulationInput{click(0, 10, 8)}, DurationMs: 40000,
			Others: []gameplay.SimulationActor{player(corridorMiddle), player(bendMiddle)},
		},
	}
}

// randomScenarios walks between random pairs of navigation mesh triangles. Some pairs may be
// unreachable from one another, in which case the npc is expected to stay where it is.
//
// Each scenario can be shared with a crowd of other npcs doing the same. The scenario's own
// npc walks between the same points whatever the size of the crowd, so the same scenario run
// with and without one shows what the crowd cost it.
func randomScenarios(sim *gameplay.Simulation, count int, seed int64, crowd int, mixed bool) []gameplay.SimulationScenario {
	// Only walk between points the collider fits at; slivers of mesh can be closer to a wall
	// at their center than the collider is wide.
	var centroids []math.Vector
	for _, centroid := range sim.MeshCentroids() {
		if sim.IsClear(centroid) {
			centroids = append(centroids, centroid)
		}
	}
	rng := rand.New(rand.NewSource(seed))
	crowdRng := rand.New(rand.NewSource(seed + 1))

	var scenarios []gameplay.SimulationScenario
	for i := 0; i < count; i++ {
		scenario := gameplay.SimulationScenario{
			Name:       fmt.Sprintf("random-%02d", i+1),
			Start:      centroids[rng.Intn(len(centroids))],
			Inputs:     []gameplay.SimulationInput{{Target: centroids[rng.Intn(len(centroids))]}},
			DurationMs: 60000,
		}

		starts := []math.Vector{scenario.Start}
		for j := 0; j < crowd; j++ {
			start, ok := separatedPoint(crowdRng, centroids, starts)
			if !ok {
				break
			}
			starts = append(starts, start)

			// Every other npc reroutes, as on the default map
			behavior := gameplay.NpcBehaviorReroute
			if mixed {
				behavior = []gameplay.NpcBehavior{
					gameplay.NpcBehaviorReroute, gameplay.NpcBehaviorWait, gameplay.NpcBehaviorReroute,
					gameplay.NpcBehaviorHold, gameplay.NpcBehaviorReroute, gameplay.NpcBehaviorShove,
				}[j%6]
			}

			scenario.Others = append(scenario.Others, gameplay.SimulationActor{
				Name:     fmt.Sprintf("npc-%d", j+2),
				Start:    start,
				Inputs:   []gameplay.SimulationInput{{Target: centroids[crowdRng.Intn(len(centroids))]}},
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

	for attempt := 0; attempt < 100; attempt++ {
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
