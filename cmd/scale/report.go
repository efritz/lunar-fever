package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/efritz/lunar-fever/internal/game/world/simulation/scale"
)

// Report is everything a run measured, and the flags it was measured with.
type Report struct {
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Procs     int    `json:"procs"`

	Ladder string `json:"ladder,omitempty"`
	Seed   int64  `json:"seed"`
	Warmup int    `json:"warmup_steps"`
	Steps  int    `json:"steps"`
	Repeat int    `json:"repeat"`

	Results []Result `json:"results"`
}

// Result is what was measured of one size.
type Result struct {
	Name  string `json:"name"`
	Rooms int    `json:"rooms"`
	Npcs  int    `json:"npcs"`
	Steps int    `json:"steps"`

	Shape     scale.Shape `json:"shape"`
	Digest    string      `json:"digest"`
	Retargets int64       `json:"retargets"`

	Build   Build        `json:"build"`
	Update  Update       `json:"update"`
	Systems []SystemTime `json:"systems"`
	Memory  Memory       `json:"memory"`
}

// Build is how long making the base took.
type Build struct {
	// MapMs is making the tile map, WorldMs building the navigation mesh, rooms, and the
	// bodies of the walls, and SpawnMs putting the npcs on it.
	MapMs   float64 `json:"map_ms"`
	WorldMs float64 `json:"world_ms"`
	SpawnMs float64 `json:"spawn_ms"`
}

// Update is how long a step took, over the steps measured. A step is the update systems and
// sending an idle npc somewhere.
type Update struct {
	MeanMs float64 `json:"mean_ms"`
	P50Ms  float64 `json:"p50_ms"`
	P99Ms  float64 `json:"p99_ms"`
	MaxMs  float64 `json:"max_ms"`
}

// SystemTime is the mean time of one system in a step, and its share of the systems'.
type SystemTime struct {
	Name    string  `json:"name"`
	MeanMs  float64 `json:"mean_ms"`
	Percent float64 `json:"percent"`
}

// Memory is what a step allocated and what the run left alive.
type Memory struct {
	AllocsPerStep   float64 `json:"allocs_per_step"`
	BytesPerStep    float64 `json:"bytes_per_step"`
	GCCycles        uint32  `json:"gc_cycles"`
	GCPauseMs       float64 `json:"gc_pause_ms"`
	LiveHeapMB      float64 `json:"live_heap_mb"`
	LiveHeapObjects uint64  `json:"live_heap_objects"`
}

func (r Report) write(path string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func readReport(path string) (Report, error) {
	var r Report

	data, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("reading %s: %w", path, err)
	}

	return r, nil
}

// growthWarning is the exponent above which the time of a step is said to grow faster than
// the crowd. A cost that is the same for each npc grows with an exponent of one, and a
// little over is the cost of a larger base for each npc to find its way through.
const growthWarning = 1.25

// exponent returns n such that the time grew as the size to the power n between two sizes,
// and false if the sizes are the same or either time is nothing.
func exponent(smaller, larger Result, size func(Result) float64) (float64, bool) {
	a, b := size(smaller), size(larger)
	if a <= 0 || b <= a || smaller.Update.MeanMs <= 0 || larger.Update.MeanMs <= 0 {
		return 0, false
	}

	return math.Log(larger.Update.MeanMs/smaller.Update.MeanMs) / math.Log(b/a), true
}

func npcCount(r Result) float64 { return float64(r.Npcs) }

func printReport(w io.Writer, report Report) {
	fmt.Fprintln(w, "workload: the same on every run of these flags, on one kind of processor")

	tw := tabwriter.NewWriter(w, 2, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "name\trooms\ttiles\tbodies\tnodes\tnpcs\tretargets\tdigest\t")
	for _, r := range report.Results {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t\n", r.Name, r.Rooms, r.Shape.Tiles, r.Shape.StaticBodies, r.Shape.Nodes, r.Npcs, r.Retargets, r.Digest)
	}
	tw.Flush()

	fmt.Fprintf(w, "\nmeasured: %s %s/%s on %d procs; the least of %d runs of %d steps after %d that are not measured\n",
		report.GoVersion, report.OS, report.Arch, report.Procs, report.Repeat, report.Steps, report.Warmup)

	tw = tabwriter.NewWriter(w, 2, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "name\tworld ms\tstep ms\tp50\tp99\tmax\tµs/npc\tgrowth\tallocs\tB/step\tgc\tlive MB\t")

	var warnings []string
	for i, r := range report.Results {
		growth := "-"
		if i > 0 {
			if n, ok := exponent(report.Results[i-1], r, npcCount); ok {
				growth = fmt.Sprintf("n^%.2f", n)

				if n > growthWarning {
					warnings = append(warnings, fmt.Sprintf("the step grew as npcs^%.2f from %s to %s, where a cost the same for each npc grows as npcs^1", n, report.Results[i-1].Name, r.Name))
				}
			}
		}

		perNpc := "-"
		if r.Npcs > 0 {
			perNpc = fmt.Sprintf("%.2f", 1000*r.Update.MeanMs/float64(r.Npcs))
		}

		fmt.Fprintf(tw, "%s\t%.1f\t%.4f\t%.4f\t%.4f\t%.3f\t%s\t%s\t%.1f\t%.0f\t%d\t%.1f\t\n",
			r.Name, r.Build.MapMs+r.Build.WorldMs+r.Build.SpawnMs, r.Update.MeanMs, r.Update.P50Ms, r.Update.P99Ms, r.Update.MaxMs,
			perNpc, growth, r.Memory.AllocsPerStep, r.Memory.BytesPerStep, r.Memory.GCCycles, r.Memory.LiveHeapMB)
	}
	tw.Flush()

	fmt.Fprintln(w, "\nwhere a step goes, the costliest systems of each size:")
	for _, r := range report.Results {
		var parts []string
		for _, system := range r.Systems[:min(3, len(r.Systems))] {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", system.Name, system.Percent))
		}

		fmt.Fprintf(w, "  %s: %s\n", r.Name, strings.Join(parts, ", "))
	}

	for _, warning := range warnings {
		fmt.Fprintln(w, "\nsuperlinear:", warning)
	}
}

// compare prints how each size of a report differs from the same size in an earlier one, and
// returns how many are slower or allocate more. A time is compared only against the same
// kind of machine, and is said to be slower only past the tolerance, in percent, since the
// same code does not take the same time twice.
func compare(w io.Writer, earlier, current Report, tolerance float64) (findings int) {
	fmt.Fprintf(w, "\ncompared with the baseline (%s %s/%s, %d procs; tolerance %.0f%%):\n", earlier.GoVersion, earlier.OS, earlier.Arch, earlier.Procs, tolerance)

	comparable := earlier.OS == current.OS && earlier.Arch == current.Arch && earlier.Procs == current.Procs
	if !comparable {
		fmt.Fprintln(w, "  the baseline is of another kind of machine: times are shown but not judged, allocations are")
	}

	sameRun := earlier.Seed == current.Seed && earlier.Steps == current.Steps && earlier.Warmup == current.Warmup
	if !sameRun {
		fmt.Fprintln(w, "  the baseline used another seed or number of steps: digests are not compared")
	}

	tw := tabwriter.NewWriter(w, 2, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "name\tstep ms\tchange\tallocs\tB/step\tdigest\tverdict\t")

	for _, r := range current.Results {
		i := slices.IndexFunc(earlier.Results, func(e Result) bool { return e.Name == r.Name })
		if i < 0 {
			fmt.Fprintf(tw, "%s\t-\t-\t-\t-\t-\tnot in the baseline\t\n", r.Name)
			continue
		}

		e := earlier.Results[i]
		change := 100 * (r.Update.MeanMs/e.Update.MeanMs - 1)

		var verdicts []string
		if comparable && change > tolerance {
			verdicts = append(verdicts, "slower")
		}

		// Allocations do not vary with the load, so they are held to much less. A few more an
		// update is a closure or a slice that a change began to make.
		if r.Memory.AllocsPerStep > e.Memory.AllocsPerStep*1.1+2 {
			verdicts = append(verdicts, "allocates more")
		}

		digest := "same"
		switch {
		case !sameRun || !comparable:
			digest = "-"
		case r.Digest != e.Digest:
			digest = "changed"
			verdicts = append(verdicts, "behaves differently")
		}

		verdict := "ok"
		if len(verdicts) > 0 {
			verdict = strings.Join(verdicts, ", ")
		}
		if slices.Contains(verdicts, "slower") || slices.Contains(verdicts, "allocates more") {
			findings++
		}

		fmt.Fprintf(tw, "%s\t%.4f -> %.4f\t%+.0f%%\t%.1f -> %.1f\t%.0f -> %.0f\t%s\t%s\t\n",
			r.Name, e.Update.MeanMs, r.Update.MeanMs, change, e.Memory.AllocsPerStep, r.Memory.AllocsPerStep, e.Memory.BytesPerStep, r.Memory.BytesPerStep, digest, verdict)
	}
	tw.Flush()

	return findings
}
