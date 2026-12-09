package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/simulation/scale"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
)

// npcsPerRoom is how many npcs a base has for each room when nobody says: a crowd denser than
// the default map's, which has a little more than one for each of its rooms.
const npcsPerRoom = 3

// size is a base and a crowd to measure.
type size struct {
	name  string
	rooms int
	npcs  int
}

// settings are what is the same for every size of a run.
type settings struct {
	seed          int64
	warmup, steps int
	tuning        world.Tuning
	player        bool
	routines      bool
}

// measureBest measures a size several times and returns the run with the least mean time
// for a step. Other work on the machine only ever adds to a time, so the least of several is
// the one that says most about the code, and a result is as good as the quietest moment
// that was caught. The workload is the same each time, so every run has one digest.
func measureBest(s size, set settings, repeat int, profiler *phasedProfiler) (best Result, snapshot telemetry.Snapshot, err error) {
	var build Build

	for i := range repeat {
		// Only the last run is profiled, so that a profile is of one run and not of several
		result, taken, err := measure(s, set, i == repeat-1, profiler)
		if err != nil {
			return Result{}, telemetry.Snapshot{}, err
		}

		// The build is kept at its quickest apart from the steps: it too is only ever slowed
		if i == 0 {
			build = result.Build
		} else {
			build = Build{MapMs: min(build.MapMs, result.Build.MapMs), WorldMs: min(build.WorldMs, result.Build.WorldMs), SpawnMs: min(build.SpawnMs, result.Build.SpawnMs)}
		}

		if i == 0 || result.Update.MeanMs < best.Update.MeanMs {
			best, snapshot = result, taken
		}
	}

	best.Build = build
	return best, snapshot, nil
}

// measure builds the base and the crowd, runs the steps that are not measured, and then the
// steps that are. It collects the garbage before the steps so that what was left by the
// build does not fall in the time of them.
func measure(s size, set settings, last bool, profiler *phasedProfiler) (Result, telemetry.Snapshot, error) {
	result := Result{Name: s.name, Rooms: s.rooms, Npcs: s.npcs}

	if err := profiler.begin("build", last); err != nil {
		return result, telemetry.Snapshot{}, err
	}

	started := time.Now()
	layout, err := scale.NewLayout(s.rooms)
	if err != nil {
		return result, telemetry.Snapshot{}, err
	}
	result.Build.MapMs = millis(time.Since(started))

	started = time.Now()
	ctx, manager := systems.NewWorld(layout.TileMap, world.WithTuning(set.tuning))
	result.Build.WorldMs = millis(time.Since(started))

	started = time.Now()
	var options []scale.Option
	if set.routines {
		options = append(options, scale.WithRoutines())
	}

	workload, err := scale.NewWorkload(ctx, manager, layout, s.npcs, set.seed, options...)
	if err != nil {
		return result, telemetry.Snapshot{}, err
	}
	if set.player {
		if err := workload.AddPlayer(); err != nil {
			return result, telemetry.Snapshot{}, err
		}
	}
	result.Build.SpawnMs = millis(time.Since(started))

	if err := profiler.end("build"); err != nil {
		return result, telemetry.Snapshot{}, err
	}

	for range set.warmup {
		workload.Step()
	}

	runtime.GC()

	if err := profiler.begin("steps", last); err != nil {
		return result, telemetry.Snapshot{}, err
	}

	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	telemetry.Enable()

	times := make([]time.Duration, set.steps)
	for i := range set.steps {
		started := time.Now()
		workload.Step()
		times[i] = time.Since(started)
	}

	telemetry.Disable()
	snapshot := telemetry.Take()

	var after runtime.MemStats
	runtime.ReadMemStats(&after)

	if err := profiler.end("steps"); err != nil {
		return result, telemetry.Snapshot{}, err
	}

	runtime.GC()

	var live runtime.MemStats
	runtime.ReadMemStats(&live)

	steps := float64(set.steps)
	result.Steps = set.steps
	result.Shape = workload.Shape()
	result.Digest = fmt.Sprintf("%016x", workload.Digest())
	result.Retargets = workload.Retargets()
	result.Update = updateTimes(times)
	result.Systems = systemTimes(snapshot)
	result.Memory = Memory{
		AllocsPerStep:   float64(after.Mallocs-before.Mallocs) / steps,
		BytesPerStep:    float64(after.TotalAlloc-before.TotalAlloc) / steps,
		GCCycles:        after.NumGC - before.NumGC,
		GCPauseMs:       float64(after.PauseTotalNs-before.PauseTotalNs) / 1e6,
		LiveHeapMB:      float64(live.HeapAlloc) / 1e6,
		LiveHeapObjects: live.HeapObjects,
	}

	// Keep what is measured alive until here, so that it is not collected before it is read
	runtime.KeepAlive(workload)

	return result, snapshot, nil
}

func millis(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// updateTimes summarizes how long each step took.
func updateTimes(times []time.Duration) Update {
	var total time.Duration
	for _, d := range times {
		total += d
	}

	sorted := slices.Clone(times)
	slices.Sort(sorted)

	// The step at or above a share of the steps
	at := func(share float64) float64 {
		return millis(sorted[min(len(sorted)-1, int(share*float64(len(sorted))))])
	}

	return Update{
		MeanMs: millis(total) / float64(len(times)),
		P50Ms:  at(0.50),
		P99Ms:  at(0.99),
		MaxMs:  millis(sorted[len(sorted)-1]),
	}
}

// systemTimes lists the mean time of each system in a step, costliest first. The systems are
// the spans one level below "systems", which is how the system manager records them.
func systemTimes(snapshot telemetry.Snapshot) []SystemTime {
	var total float64
	var found []SystemTime

	for i, span := range snapshot.Spans {
		if span.Name != "systems" || span.Depth != 0 {
			continue
		}

		total = span.MeanMs
		for _, child := range snapshot.Spans[i+1:] {
			if child.Depth <= span.Depth {
				break
			}
			if child.Depth == span.Depth+1 {
				found = append(found, SystemTime{Name: child.Name, MeanMs: child.MeanMs})
			}
		}
	}

	for i := range found {
		if total > 0 {
			found[i].Percent = 100 * found[i].MeanMs / total
		}
	}

	slices.SortStableFunc(found, func(a, b SystemTime) int {
		switch {
		case a.MeanMs > b.MeanMs:
			return -1
		case a.MeanMs < b.MeanMs:
			return 1
		default:
			return 0
		}
	})

	return found
}
