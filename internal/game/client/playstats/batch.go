package playstats

import (
	"slices"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/window"
	worldstats "github.com/efritz/lunar-fever/internal/game/world/playstats"
)

const (
	// schema is the version of a batch that the game writes and the server knows.
	schema = 1

	// BatchSamples is how many samples go in a batch: a minute of play at a sample every ten
	// seconds of the world's clock.
	BatchSamples = 6

	// maxLabel is the most characters of a version or a platform the server takes.
	maxLabel = 64
)

// Map names the map a game is played on, as a batch says it: the built-in level or one saved
// from the editor, and nothing of what is on it.
type Map string

const (
	MapBuiltin Map = "builtin"
	MapSaved   Map = "saved"
)

// header is what a batch says once of the game it is from.
type header struct {
	Schema        int    `json:"schema"`
	Session       string `json:"session"`
	Seq           int    `json:"seq"`
	Version       string `json:"version"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	Map           Map    `json:"map"`
	SampleEveryMs int64  `json:"sample_every_ms"`
}

// sample is a sample of the world with the frame times of the seconds since the sample before.
// The frame fields are absent when no second was measured, as in a test.
type sample struct {
	worldstats.Sample

	FrameMsP50   *float64 `json:"frame_ms_p50,omitempty"`
	FrameMsP99   *float64 `json:"frame_ms_p99,omitempty"`
	FrameMsMax   *float64 `json:"frame_ms_max,omitempty"`
	UpdateMsP99  *float64 `json:"update_ms_p99,omitempty"`
	FPS          *float64 `json:"fps,omitempty"`
	CPUMs        *float64 `json:"cpu_ms,omitempty"`
	GCPauseMsMax *float64 `json:"gc_pause_ms_max,omitempty"`
}

// batch is what is posted: one flat object of the header's fields and the samples beside them,
// as the server reads it.
type batch struct {
	header
	Samples []sample `json:"samples"`
}

// withRates returns the sample with the frame times of the seconds the rates are of: the
// medians of the per-second medians of the frame time, the rate, and the thread's time, and the
// worst of each second's 99th percentile and longest frame, 99th percentile update, and pause.
func withRates(s worldstats.Sample, rates []window.Rates) sample {
	out := sample{Sample: s}
	if len(rates) == 0 {
		return out
	}

	median := func(of func(window.Rates) float64) *float64 {
		values := make([]float64, len(rates))
		for i, r := range rates {
			values[i] = of(r)
		}

		slices.Sort(values)
		return &values[(len(values)-1)/2]
	}

	worst := func(of func(window.Rates) float64) *float64 {
		value := of(rates[0])
		for _, r := range rates[1:] {
			value = max(value, of(r))
		}

		return &value
	}

	out.FrameMsP50 = median(func(r window.Rates) float64 { return r.Frame.Median })
	out.FrameMsP99 = worst(func(r window.Rates) float64 { return r.Frame.P99 })
	out.FrameMsMax = worst(func(r window.Rates) float64 { return r.Frame.Max })
	out.UpdateMsP99 = worst(func(r window.Rates) float64 { return r.Update.P99 })
	out.FPS = median(func(r window.Rates) float64 { return r.Frames })
	out.CPUMs = median(func(r window.Rates) float64 { return r.CPUMs })
	out.GCPauseMsMax = worst(func(r window.Rates) float64 { return r.GCPauseMs })

	return out
}

// label returns a version or a platform as the server takes it: letters, digits, dots,
// dashes, and underscores, with each run of anything else made a dash, and no longer than
// maxLabel. A development build is named "dev (<commit>)", which becomes "dev-<commit>".
func label(name string) string {
	var b strings.Builder
	dash := false

	for _, r := range name {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".-_", r)) {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if len(out) > maxLabel {
		out = out[:maxLabel]
	}

	return out
}
