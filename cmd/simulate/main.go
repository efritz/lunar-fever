// Command simulate runs scripted npc movement scenarios against the gameplay update
// systems without opening a window, and writes PNG images of each run for inspection.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/profiling"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/efritz/lunar-fever/internal/gameplay/world/simulation"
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

	tileMap := maps.NewTestMap()
	if *mapPath == "default" {
		tileMap = world.NewDefaultTileMap()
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

	sim := simulation.New(tileMap)

	scenarios := simulation.FixedScenarios()
	if *mapPath != "" || !*fixed {
		scenarios = nil
	}
	for _, scenario := range simulation.RandomScenarios(sim, *random, *seed, *crowd, *mixed) {
		scenario.RemoveArrived = *removeArrived
		scenarios = append(scenarios, scenario)
	}

	if *walk != "" {
		var from, to math.Vector
		if _, err := fmt.Sscanf(*walk, "%f,%f:%f,%f", &from.X, &from.Y, &to.X, &to.Y); err != nil {
			panic("walk must look like x1,y1:x2,y2: " + err.Error())
		}

		scenarios = []simulation.Scenario{{
			Name:       "walk",
			Start:      from,
			Inputs:     []simulation.Input{{Target: to}},
			DurationMs: 60000,
		}}
	}

	overview := simulation.View{
		MaxX:         float32(tileMap.Width() * constants.TileSize),
		MaxY:         float32(tileMap.Height() * constants.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
	}

	var summary simulation.Summary
	for _, scenario := range scenarios {
		if *only != "" && scenario.Name != *only {
			continue
		}

		result := sim.Run(scenario)
		summary.Add(result)

		if *trace > 0 {
			for i := 0; i < len(result.Tracks[0].Frames); i += *trace / int(constants.StepMs) {
				for _, track := range result.Tracks {
					frame := track.Frames[i]
					fmt.Printf("%6dms %-6s at %4.0f,%4.0f speed %.3f blocked %5dms avoiding %d waypoints %v\n", frame.TimeMs, track.Actor.Name, frame.Position.X, frame.Position.Y, frame.Speed, frame.BlockedMs, frame.Avoiding, frame.Waypoints)
				}
			}
		}
		metrics := result.Tracks[0].Metrics()

		// Label elapsed time along the trajectories when there is more than one to compare
		view := overview
		if len(result.Tracks) > 1 {
			view.LabelEveryMs = 1000
		}

		path := filepath.Join(*outDir, scenario.Name+".png")
		if err := simulation.Render(path, sim, result, view, scenario.Name, metrics.String()); err != nil {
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

			for j, episode := range track.ContactEpisodes() {
				if j >= *closeups {
					break
				}

				view := simulation.View{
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
				if err := simulation.Render(path, sim, result, view, title, subtitle); err != nil {
					panic(err)
				}
			}
		}
	}

	fmt.Print(summary.String())
	fmt.Println("images written to", *outDir)
}
