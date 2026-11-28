package telemetry

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"sort"
	"strings"
	"time"
)

// Snapshot is what was recorded since the last Reset.
type Snapshot struct {
	ElapsedSec float64 `json:"elapsed_sec"`

	// FramesPerSec and the update and render rates come from the spans the game loop records
	// as frame, frame/update and frame/render. They are zero when there are no such spans,
	// as in a headless run.
	FramesPerSec  float64 `json:"frames_per_sec"`
	UpdatesPerSec float64 `json:"updates_per_sec"`
	RendersPerSec float64 `json:"renders_per_sec"`

	Runtime RuntimeStats `json:"runtime"`

	// Spans lists the recorded spans depth first, the costliest child of each span first.
	Spans []SpanStats `json:"spans"`
}

// SpanStats describes one node of the span tree. Durations are in milliseconds.
type SpanStats struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Depth int    `json:"depth"`
	Calls int64  `json:"calls"`

	// TotalMs includes time spent in child spans and SelfMs does not.
	TotalMs float64 `json:"total_ms"`
	SelfMs  float64 `json:"self_ms"`

	// WallPercent and SelfWallPercent are TotalMs and SelfMs as a share of the time the
	// window has been open.
	WallPercent     float64 `json:"wall_percent"`
	SelfWallPercent float64 `json:"self_wall_percent"`

	MeanMs float64 `json:"mean_ms"`
	MaxMs  float64 `json:"max_ms"`

	// P50Ms, P95Ms, and P99Ms are taken over the most recent calls only.
	P50Ms float64 `json:"p50_ms"`
	P95Ms float64 `json:"p95_ms"`
	P99Ms float64 `json:"p99_ms"`
}

// RuntimeStats describes what the Go runtime did during the window.
type RuntimeStats struct {
	GCCycles      uint32  `json:"gc_cycles"`
	GCPauseMs     float64 `json:"gc_pause_ms"`
	AllocsPerSec  float64 `json:"allocs_per_sec"`
	AllocMBPerSec float64 `json:"alloc_mb_per_sec"`
	HeapInUseMB   float64 `json:"heap_in_use_mb"`
}

type runtimeCounters struct {
	mallocs    uint64
	totalAlloc uint64
	numGC      uint32
	pauseNs    uint64
}

func readRuntimeCounters() runtimeCounters {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return runtimeCounters{
		mallocs:    stats.Mallocs,
		totalAlloc: stats.TotalAlloc,
		numGC:      stats.NumGC,
		pauseNs:    stats.PauseTotalNs,
	}
}

// Take returns what has been recorded since the last Reset.
func Take() Snapshot {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	mu.Lock()
	defer mu.Unlock()

	elapsed := time.Since(since)
	snapshot := Snapshot{
		ElapsedSec: elapsed.Seconds(),
		Runtime: RuntimeStats{
			GCCycles:      stats.NumGC - baseline.numGC,
			GCPauseMs:     float64(stats.PauseTotalNs-baseline.pauseNs) / 1e6,
			AllocsPerSec:  float64(stats.Mallocs-baseline.mallocs) / elapsed.Seconds(),
			AllocMBPerSec: float64(stats.TotalAlloc-baseline.totalAlloc) / 1e6 / elapsed.Seconds(),
			HeapInUseMB:   float64(stats.HeapInuse) / 1e6,
		},
	}

	var walk func(n *node, path string, depth int)
	walk = func(n *node, path string, depth int) {
		children := make([]*node, 0, len(n.children))
		for _, child := range n.children {
			if child.calls > 0 {
				children = append(children, child)
			}
		}
		sort.Slice(children, func(i, j int) bool {
			if children[i].totalNs != children[j].totalNs {
				return children[i].totalNs > children[j].totalNs
			}
			return children[i].name < children[j].name
		})

		for _, child := range children {
			childPath := child.name
			if path != "" {
				childPath = path + "/" + child.name
			}

			percentiles := child.percentiles(0.50, 0.95, 0.99)
			snapshot.Spans = append(snapshot.Spans, SpanStats{
				Path:            childPath,
				Name:            child.name,
				Depth:           depth,
				Calls:           child.calls,
				TotalMs:         ms(child.totalNs),
				SelfMs:          ms(child.totalNs - child.childNs),
				WallPercent:     100 * float64(child.totalNs) / float64(elapsed),
				SelfWallPercent: 100 * float64(child.totalNs-child.childNs) / float64(elapsed),
				MeanMs:          ms(child.totalNs) / float64(child.calls),
				MaxMs:           ms(child.maxNs),
				P50Ms:           ms(percentiles[0]),
				P95Ms:           ms(percentiles[1]),
				P99Ms:           ms(percentiles[2]),
			})

			walk(child, childPath, depth+1)
		}
	}
	walk(root, "", 0)

	for _, span := range snapshot.Spans {
		perSec := float64(span.Calls) / snapshot.ElapsedSec

		switch span.Path {
		case "frame":
			snapshot.FramesPerSec = perSec
		case "frame/update":
			snapshot.UpdatesPerSec = perSec
		case "frame/render":
			snapshot.RendersPerSec = perSec
		}
	}

	return snapshot
}

func ms(ns int64) float64 {
	return float64(ns) / 1e6
}

// WriteJSON writes the snapshot as indented JSON.
func (s Snapshot) WriteJSON(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(s)
}

// WriteText writes the snapshot as a table with one row per span, indented by depth.
func (s Snapshot) WriteText(w io.Writer) {
	fmt.Fprintf(w, "window %.1fs", s.ElapsedSec)
	if s.FramesPerSec > 0 {
		fmt.Fprintf(w, ": %.1f frames/s (%.1f updates/s, %.1f renders/s)", s.FramesPerSec, s.UpdatesPerSec, s.RendersPerSec)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(
		w, "runtime: %d gc cycles pausing %.2fms, %.0f allocs/s (%.2f MB/s), %.1f MB heap in use\n\n",
		s.Runtime.GCCycles, s.Runtime.GCPauseMs, s.Runtime.AllocsPerSec, s.Runtime.AllocMBPerSec, s.Runtime.HeapInUseMB,
	)

	width := len("span")
	for _, span := range s.Spans {
		width = max(width, 2*span.Depth+len(span.Name))
	}

	fmt.Fprintf(w, "%-*s %9s %8s %7s %8s %7s %9s %9s %9s\n", width, "span", "calls", "wall%", "self%", "mean ms", "p50 ms", "p95 ms", "p99 ms", "max ms")
	for _, span := range s.Spans {
		fmt.Fprintf(
			w, "%-*s %9d %7.1f%% %6.1f%% %8.3f %7.3f %9.3f %9.3f %9.3f\n",
			width, strings.Repeat("  ", span.Depth)+span.Name,
			span.Calls, span.WallPercent, span.SelfWallPercent, span.MeanMs, span.P50Ms, span.P95Ms, span.P99Ms, span.MaxMs,
		)
	}
}
