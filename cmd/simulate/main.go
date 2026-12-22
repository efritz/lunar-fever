// Command simulate runs scripted npc movement scenarios against the gameplay update
// systems without opening a window, and writes PNG images of each run for inspection.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/profiling"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/playstats"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
	"github.com/efritz/lunar-fever/internal/game/world/simulation/report"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "simulate:", err)
		os.Exit(1)
	}
}

// run is the whole of the command: it reads the flags in args, runs the scenarios they ask
// for, writes an image of each, and prints how every npc got on to stdout. What it prints
// is the same on every run of the same flags apart from the last line, which names the
// directory the images went to, so the text of two runs can be compared.
func run(args []string, stdout io.Writer) (err error) {
	flags := flag.NewFlagSet("simulate", flag.ContinueOnError)
	outDir := flags.String("out", filepath.Join(os.TempDir(), "lunar-fever-simulation"), "directory to write images to")
	only := flags.String("scenario", "", "run only the scenario with this name")
	closeups := flags.Int("closeups", 3, "maximum number of contact closeups per scenario")
	mapPath := flags.String("map", "", "map file saved from the editor to simulate, with the items placed on it, instead of the built-in test map, or \"default\" for the game's default map (random scenarios only)")
	random := flags.Int("random", 0, "number of additional scenarios between random points of the navigation mesh")
	seed := flags.Int64("seed", 1, "seed for random scenarios")
	crowd := flags.Int("crowd", 0, "number of additional npcs walking between random points in each random scenario")
	mixed := flags.Bool("mixed", false, "give the npcs of each random scenario a mix of behaviors instead of having them all reroute")
	removeArrived := flags.Bool("remove-arrived", false, "take each npc of a random scenario off the map once it has nowhere left to go")
	fixed := flags.Bool("fixed", true, "run the fixed scenarios on the built-in test map")
	breach := flags.Bool("breach", false, "run the scenarios in which a wall or door of the built-in test map is breached; not with -map")
	infect := flags.Bool("infect", false, "run the scenarios in which an infected body infects the scientists near it, in the built-in test map; not with -map")
	suspicion := flags.Bool("suspicion", false, "run the scenarios in which an infected body walks, runs, carries a charge, or is out of the place of its role in front of npcs that watch it, or stands beside a calm, a watching, or a cornered npc to infect it, in the built-in test map; not with -map")
	poison := flags.Bool("poison", false, "run the scenarios in which poison is released in the built-in test map; not with -map")
	routine := flags.Bool("routine", false, "run the scenarios in which npcs keep the routine of a freight handler, in the built-in test map; not with -map or -air-lock")
	robot := flags.Bool("robot", false, "run the scenario in which a robot vacuum sweeps the rooms of the built-in test map, goes round a body in its way, and flees an infected carrier; not with -map or -air-lock")
	airLock := flags.Bool("air-lock", false, "run the scenarios of the built-in air lock test map, a row of two rooms with an air lock between them, instead of the scenarios of the test map; not with -map, -breach, -infect, -poison, -suspicion, or -routine")
	walk := flags.String("walk", "", "run a single walk between two world positions, given as x1,y1:x2,y2")
	trace := flags.Int("trace", 0, "print where every body is at intervals of this many milliseconds")
	cpuProfile := flags.String("cpuprofile", "", "file to write a cpu profile of the run to")
	memProfile := flags.String("memprofile", "", "file to write an allocation profile of the run to")
	telemetry := flags.Bool("telemetry", false, "print how much time each system took once the run is over")
	statsPath := flags.String("stats", "", "file to write the play stats samples of every scenario run to, as JSON lines with the scenario's name")
	statsEveryMs := flags.Int64("stats-every", constants.PlayStatsSampleEveryMs, "milliseconds of the world's clock between two play stats samples of a scenario (with -stats)")
	tuningPath := flags.String("tuning", "", "JSON file of the numbers that tune the world, by path, laid over the defaults: {\"motes\": {\"dust_density\": 3}}")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *statsEveryMs <= 0 {
		return fmt.Errorf("-stats-every must be a positive number of milliseconds, not %d", *statsEveryMs)
	}
	if *breach && *mapPath != "" {
		// Dropping them without a word would look like a run in which nothing was breached
		return fmt.Errorf("the -breach scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}

	if *infect && *mapPath != "" {
		return fmt.Errorf("the -infect scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}
	if *suspicion && *mapPath != "" {
		return fmt.Errorf("the -suspicion scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}
	if *routine && *mapPath != "" {
		return fmt.Errorf("the -routine scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}
	if *robot && *mapPath != "" {
		return fmt.Errorf("the -robot scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}
	if *poison && *mapPath != "" {
		return fmt.Errorf("the -poison scenarios are of the built-in test map and cannot run on -map %s", *mapPath)
	}

	if *airLock {
		// These are of other maps, and dropping them without a word would look like a run of them
		for _, other := range []struct {
			name string
			set  bool
		}{{"-map", *mapPath != ""}, {"-breach", *breach}, {"-infect", *infect}, {"-poison", *poison}, {"-suspicion", *suspicion}, {"-routine", *routine}, {"-robot", *robot}} {
			if other.set {
				return fmt.Errorf("the -air-lock scenarios are of the built-in air lock test map and cannot run with %s", other.name)
			}
		}
	}

	var worldOptions []world.Option
	if *tuningPath != "" {
		tuning, err := readTuning(*tuningPath)
		if err != nil {
			return err
		}

		worldOptions = append(worldOptions, world.WithTuning(tuning))
	}

	// Profiling covers the whole run, including building the navigation mesh
	profiler, err := profiling.Start(profiling.Options{CPUProfile: *cpuProfile, MemProfile: *memProfile, Telemetry: *telemetry})
	if err != nil {
		return err
	}
	defer func() {
		if stopErr := profiler.Stop(); err == nil {
			err = stopErr
		}
	}()

	if err := os.MkdirAll(*outDir, 0755); err != nil {
		return err
	}

	// The level is what the simulator places of it: its base, and not who is in it
	played := level.Level{TileMap: maps.NewTestMap()}
	if *airLock {
		played = level.Level{TileMap: maps.NewAirLockTestMap()}
	} else if *mapPath == "default" {
		played = level.Default()
	} else if *mapPath != "" {
		f, err := os.Open(*mapPath)
		if err != nil {
			return err
		}
		defer f.Close()

		tileMap, items, err := maps.ReadMap(f)
		if err != nil {
			return fmt.Errorf("reading %s: %w", *mapPath, err)
		}

		played = level.Edited(tileMap, items)

		// The simulator has actors of its own, and no player to place
		played.PlayerUnplaced = false
	}
	tileMap := played.TileMap

	sim := simulation.New(played, worldOptions...)
	for _, problem := range sim.Problems() {
		fmt.Fprintln(stdout, "level:", problem)
	}

	var stats *statsWriter
	if *statsPath != "" {
		stats, err = newStatsWriter(*statsPath)
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := stats.Close(); err == nil {
				err = closeErr
			}
		}()

		sim.SampleStats(*statsEveryMs)
	}

	scenarios := simulation.FixedScenarios()
	if *mapPath != "" || !*fixed || *airLock {
		scenarios = nil
	}
	if *airLock {
		scenarios = simulation.AirLockScenarios()
	}
	if *breach {
		scenarios = append(scenarios, simulation.BreachScenarios()...)
	}
	if *poison {
		scenarios = append(scenarios, simulation.PoisonScenarios()...)
	}
	if *infect {
		scenarios = append(scenarios, simulation.InfectionScenarios()...)
	}
	if *routine {
		scenarios = append(scenarios, simulation.RoutineScenarios()...)
		scenarios = append(scenarios, simulation.DeliveryScenarios()...)
	}

	if *suspicion {
		scenarios = append(scenarios, simulation.SuspicionScenarios()...)
	}
	if *robot {
		scenarios = append(scenarios, simulation.RobotScenarios()...)
	}
	for _, scenario := range simulation.RandomScenarios(sim, *random, *seed, *crowd, *mixed) {
		scenario.RemoveArrived = *removeArrived
		scenarios = append(scenarios, scenario)
	}

	if *walk != "" {
		var from, to math.Vector
		if _, err := fmt.Sscanf(*walk, "%f,%f:%f,%f", &from.X, &from.Y, &to.X, &to.Y); err != nil {
			return fmt.Errorf("walk must look like x1,y1:x2,y2: %w", err)
		}

		scenarios = []simulation.Scenario{{
			Name:       "walk",
			Start:      from,
			Inputs:     []simulation.Input{{Target: to}},
			DurationMs: 60000,
		}}
	}

	overview := report.View{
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

		if stats != nil {
			if err := stats.Write(scenario.Name, result.Stats); err != nil {
				return err
			}
		}

		if *trace > 0 {
			// An interval shorter than an update prints every update
			every := max(1, *trace/int(constants.StepMs))

			for i := 0; i < len(result.Tracks[0].Frames); i += every {
				for _, track := range result.Tracks {
					frame := track.Frames[i]
					fmt.Fprintf(stdout, "%6dms %-6s at %4.0f,%4.0f speed %.3f blocked %5dms avoiding %d waypoints %v\n", frame.TimeMs, track.Actor.Name, frame.Position.X, frame.Position.Y, frame.Speed, frame.BlockedMs, frame.Avoiding, frame.Waypoints)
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
		if err := report.Render(path, sim, result, view, scenario.Name, report.Metrics(metrics)); err != nil {
			return err
		}

		for i, track := range result.Tracks {
			metrics := track.Metrics()

			name := ""
			if i == 0 {
				name = scenario.Name
			}

			// The totals describe how the npcs behave, so they leave out scripted bodies
			if track.Actor.Scripted {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", name, track.Actor.Name, report.Scripted(metrics))
				continue
			}
			line := report.Metrics(metrics)
			if track.Actor.Wears != simulation.WearsNothing {
				line += fmt.Sprintf(" | ended with %.0f health", metrics.EndHealth)
			}
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", name, track.Actor.Name, line)

			for j, episode := range track.ContactEpisodes() {
				if j >= *closeups {
					break
				}

				view := report.View{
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
				if err := report.Render(path, sim, result, view, title, subtitle); err != nil {
					return err
				}
			}
		}

		// What the breaches did comes after the bodies, so that the first line of every
		// scenario is still that of its own npc
		for _, record := range result.Breaches {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "breach", report.Breach(record))
		}
		if result.Breached() {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "air", report.Air(result))

			for _, track := range result.Tracks {
				if metrics := track.Metrics(); metrics.SweptMs > 0 {
					fmt.Fprintf(stdout, "%-22s %-8s %s %s\n", "", "swept", track.Actor.Name, report.Swept(metrics))
				}
			}
		}

		if result.Poisoned() {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "poison", report.Poison(result))

			for _, arrival := range result.VentArrivals {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "vent", report.VentArrival(arrival))
			}
		}

		for _, infection := range result.Infections {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "infected", report.Infection(infection))
		}

		if *routine {
			for _, record := range result.Routines {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "routine", report.Routine(record))
			}
		}

		for _, record := range result.Robots {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "robot", report.Robot(record))
		}

		if *suspicion {
			for _, record := range result.Suspicions {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "suspect", report.Suspicion(record))
			}

			for _, record := range result.Alarms {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "alarm", report.Alarm(record))
			}

			for _, record := range result.Answers {
				fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "answer", report.Answer(record))
			}
		}

		// A run that infected nobody and had no player has nothing to say of hosts
		if result.HasPlayer {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "outcome", report.Outcome(result))
		} else if result.Poisoned() {
			fmt.Fprintf(stdout, "%-22s %-8s %s\n", "", "hosts", report.Hosts(result))
		}
	}

	fmt.Fprint(stdout, report.Summary(summary))
	fmt.Fprintln(stdout, "images written to", *outDir)
	return nil
}

// readTuning reads the file of a -tuning flag: the numbers it names are laid over the defaults.
func readTuning(path string) (world.Tuning, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return world.Tuning{}, err
	}

	tuning, err := world.ParseTuning(data)
	if err != nil {
		return world.Tuning{}, fmt.Errorf("reading %s: %w", path, err)
	}

	return tuning, nil
}

// statsWriter writes the play stats samples of the scenarios to a file, one JSON line a sample.
type statsWriter struct {
	file *os.File
	out  *bufio.Writer
}

// statsLine is a line of the file of -stats: a sample with the name of the scenario it is of.
type statsLine struct {
	Scenario string `json:"scenario"`
	playstats.Sample
}

func newStatsWriter(path string) (*statsWriter, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("creating the stats file: %w", err)
	}

	return &statsWriter{file: file, out: bufio.NewWriter(file)}, nil
}

// Write writes the samples of one scenario.
func (w *statsWriter) Write(scenario string, samples []playstats.Sample) error {
	encoder := json.NewEncoder(w.out)
	for _, sample := range samples {
		if err := encoder.Encode(statsLine{Scenario: scenario, Sample: sample}); err != nil {
			return fmt.Errorf("writing the stats file: %w", err)
		}
	}

	return nil
}

// Close writes what is left and closes the file.
func (w *statsWriter) Close() error {
	if err := w.out.Flush(); err != nil {
		w.file.Close()
		return fmt.Errorf("writing the stats file: %w", err)
	}

	return w.file.Close()
}
