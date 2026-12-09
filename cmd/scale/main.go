// Command scale measures what the update systems cost as the base and the crowd grow. It
// builds a base of any number of rooms, puts any number of npcs on it, keeps them walking,
// and reports the time, the allocations, and the memory of a step, with how each grew from
// the size before. It opens no window.
//
// A ladder (-ladder) runs a series of sizes and prints how the cost of a step grew along
// it. Its report can be written (-json) and compared with the report of an earlier run
// (-baseline).
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/core/profiling"
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/game/world"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "scale:", err)
		os.Exit(1)
	}
}

// run is the whole of the command. What it prints under "workload" is the same on every run
// of the same flags on one kind of processor, and what it prints under "measured" is not.
func run(args []string, stdout io.Writer) (err error) {
	flags := flag.NewFlagSet("scale", flag.ContinueOnError)
	rooms := flags.Int("rooms", 16, "number of rooms in the base")
	npcs := flags.Int("npcs", -1, "number of npcs on it; "+fmt.Sprint(npcsPerRoom)+" for each room when not given")
	seed := flags.Int64("seed", 1, "seed for where npcs start and where they are sent")
	warmup := flags.Int("warmup", 500, "steps to run before measuring, which are not measured")
	steps := flags.Int("steps", 1500, "steps to measure")
	repeat := flags.Int("repeat", 3, "times each size is measured; the run with the least time for a step is reported")
	ladder := flags.String("ladder", "", "run a series of sizes instead of one: "+strings.Join(ladderNames(), ", "))
	rungs := flags.Int("rungs", 0, "run only the first this many sizes of the ladder; all when zero")
	jsonPath := flags.String("json", "", "file to write the report to as json")
	baseline := flags.String("baseline", "", "report of an earlier run, from -json, to compare this one with")
	tolerance := flags.Float64("tolerance", 25, "percent a time may grow over the baseline before it is reported as slower")
	strict := flags.Bool("strict", false, "exit with an error if the comparison with the baseline found anything slower or allocating more")
	cpuProfile := flags.String("cpuprofile", "", "file to write a cpu profile to")
	memProfile := flags.String("memprofile", "", "file to write an allocation profile to, which holds the build as well as the steps")
	profilePhase := flags.String("profile-phase", "steps", "what the cpu profile covers: build, steps, or all")
	tuningPath := flags.String("tuning", "", "JSON file of the numbers that tune the world, by path, laid over the defaults: {\"motes\": {\"dust_density\": 3}}")
	routines := flags.Bool("routines", false, "make the npcs freight handlers that keep a routine of four stops spread over the base, in place of walking to places chosen at random")
	player := flags.Bool("player", false, "add a body the player controls, running from place to place, which the suspicion system watches")
	showTelemetry := flags.Bool("telemetry", false, "print the time of each system of the last size measured")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if *steps < 1 || *warmup < 0 || *repeat < 1 {
		return fmt.Errorf("-steps and -repeat must be at least one, and -warmup not less than zero")
	}
	if *tolerance < 0 {
		return fmt.Errorf("-tolerance may not be negative")
	}

	switch *profilePhase {
	case "build", "steps", "all":
	default:
		return fmt.Errorf("-profile-phase must be build, steps, or all, not %q", *profilePhase)
	}

	var sizes []size
	if *ladder != "" {
		if sizes, err = ladderSizes(*ladder, *rungs); err != nil {
			return err
		}
	} else {
		if *npcs < 0 {
			*npcs = npcsPerRoom * *rooms
		}
		sizes = []size{{name: fmt.Sprintf("%d-rooms-%d-npcs", *rooms, *npcs), rooms: *rooms, npcs: *npcs}}
	}

	profiler := &phasedProfiler{cpu: *cpuProfile, mem: *memProfile, phase: *profilePhase}
	if err := profiler.start(); err != nil {
		return err
	}
	defer func() {
		if stopErr := profiler.finish(); err == nil {
			err = stopErr
		}
	}()

	settings := settings{seed: *seed, warmup: *warmup, steps: *steps, tuning: world.DefaultTuning(), player: *player, routines: *routines}
	if *tuningPath != "" {
		data, err := os.ReadFile(*tuningPath)
		if err != nil {
			return err
		}
		if settings.tuning, err = world.ParseTuning(data); err != nil {
			return fmt.Errorf("reading %s: %w", *tuningPath, err)
		}
	}
	report := Report{
		GoVersion: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH, Procs: runtime.GOMAXPROCS(0),
		Ladder: *ladder, Seed: *seed, Warmup: *warmup, Steps: *steps, Repeat: *repeat,
	}

	var last telemetry.Snapshot
	for _, size := range sizes {
		result, snapshot, err := measureBest(size, settings, *repeat, profiler)
		if err != nil {
			return fmt.Errorf("%s: %w", size.name, err)
		}

		report.Results = append(report.Results, result)
		last = snapshot
	}

	printReport(stdout, report)

	if *showTelemetry {
		fmt.Fprintln(stdout)
		last.WriteText(stdout)
	}

	if *jsonPath != "" {
		if err := report.write(*jsonPath); err != nil {
			return err
		}
	}

	if *baseline != "" {
		earlier, err := readReport(*baseline)
		if err != nil {
			return err
		}

		if findings := compare(stdout, earlier, report, *tolerance); findings > 0 && *strict {
			return fmt.Errorf("%d sizes are slower or allocate more than the baseline", findings)
		}
	}

	return nil
}

// phasedProfiler starts the cpu profile when the phase it covers begins and stops it when
// that phase ends, so that a profile of the steps is not mostly the building of the base.
// The allocation profile is written once, at the end of the run.
type phasedProfiler struct {
	cpu, mem string
	phase    string

	session    *profiling.Session
	memSession *profiling.Session
	started    bool
}

// begin is called as a phase starts, and is told whether it is the one measured last.
func (p *phasedProfiler) begin(phase string, last bool) error {
	if p.cpu == "" || p.started || !last || (p.phase != "all" && p.phase != phase) {
		return nil
	}

	session, err := profiling.Start(profiling.Options{CPUProfile: p.cpu})
	if err != nil {
		return err
	}

	p.session, p.started = session, true
	return nil
}

// end is called as a phase ends.
func (p *phasedProfiler) end(phase string) error {
	if p.session == nil || p.phase == "all" || p.phase != phase {
		return nil
	}

	err := p.session.Stop()
	p.session = nil
	return err
}

// start begins the allocation profile, which has to be on before anything is allocated to
// sample it.
func (p *phasedProfiler) start() error {
	if p.mem == "" {
		return nil
	}

	session, err := profiling.Start(profiling.Options{MemProfile: p.mem})
	p.memSession = session
	return err
}

// finish stops whatever is still running, and writes the allocation profile.
func (p *phasedProfiler) finish() error {
	var err error
	if p.session != nil {
		err = p.session.Stop()
		p.session = nil
	}

	if p.memSession != nil {
		if stopErr := p.memSession.Stop(); err == nil {
			err = stopErr
		}
		p.memSession = nil
	}

	return err
}
