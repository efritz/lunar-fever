package window

import (
	"runtime"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/stretchr/testify/assert"
)

// A window counts what was added in the last second, at a rate that fills its ring many
// times over and at one that makes the ring grow while its oldest is not at the start.
func TestRateWindowCountsTheLastSecond(t *testing.T) {
	var w rateWindow

	for range 5000 {
		w.Add(10)
	}
	assert.Equal(t, 100, w.Count())

	for range 5000 {
		w.Add(1)
	}
	assert.Equal(t, 1000, w.Count())

	for range 5000 {
		w.Add(250)
	}
	assert.Equal(t, 4, w.Count())
}

// One that came more than a second after the last leaves nothing in the window.
func TestRateWindowForgetsEverythingAfterALongGap(t *testing.T) {
	var w rateWindow

	for range 10 {
		w.Add(10)
	}
	w.Add(5000)

	assert.Equal(t, 0, w.Count())
}

// Once a window has held a second at a rate, adding at that rate allocates nothing.
func TestRateWindowAddDoesNotAllocate(t *testing.T) {
	var w rateWindow

	for range 2000 {
		w.Add(1)
	}

	assert.Zero(t, testing.AllocsPerRun(1000, func() { w.Add(1) }))
}

// A report comes once a second of frames, with the rates of that second and the draws of
// a frame as they averaged over it.
func TestRateReporterSaysOnceASecond(t *testing.T) {
	r := rateReporter{readMemStats: func(*runtime.MemStats) {}}

	for range 500 {
		r.update(2, 0.5)
	}

	for i := range 99 {
		_, ok := r.frame(10, frameSample{intervalMs: 10, cpuMs: 4}, rendering.BatchStats{Flushes: 4})
		assert.False(t, ok, "frame %d", i)
	}

	rates, ok := r.frame(10, frameSample{intervalMs: 10, cpuMs: 4}, rendering.BatchStats{Flushes: 8})
	assert.True(t, ok)
	assert.Equal(t, Rates{
		Updates: 500, Frames: 100, DrawsPerFrame: 4.04,
		Update: Spread{Median: 0.5, P99: 0.5, Max: 0.5}, Frame: Spread{Median: 10, P99: 10, Max: 10},
		CPUMs: 4, GPUMs: -1,
	}, rates, "no query was read")

	_, ok = r.frame(10, frameSample{}, rendering.BatchStats{})
	assert.False(t, ok, "the next second starts again")
}

// A hitch is seen in the 99th percentile and the longest, where the median does not move.
func TestRateReporterSpreadsTheSecond(t *testing.T) {
	var r rateReporter

	for range 99 {
		r.update(1, 0.1)
	}
	r.update(1, 12)

	var rates Rates
	for i := range 100 {
		interval := 10.0
		if i == 40 {
			interval = 55
		}

		gpu := frameSample{intervalMs: interval, cpuMs: 2, gpuMs: 3, gpuRead: i%2 == 0}
		var ok bool
		if rates, ok = r.frame(10, gpu, rendering.BatchStats{}); ok {
			break
		}
	}

	assert.Equal(t, Spread{Median: 0.1, P99: 0.1, Max: 12}, rates.Update, "one slow update in a hundred is the longest, not the 99th")
	assert.Equal(t, 10.0, rates.Frame.Median)
	assert.Equal(t, 55.0, rates.Frame.Max)
	assert.InDelta(t, 3, rates.GPUMs, 1e-9, "the mean of the frames whose query was read")
	assert.InDelta(t, 2, rates.CPUMs, 1e-9)
}

func TestSpreadSamplesTakeEmptiesThem(t *testing.T) {
	var s spreadSamples
	assert.Equal(t, Spread{}, s.take())

	for i := 100; i >= 1; i-- {
		s.add(float64(i))
	}
	assert.Equal(t, Spread{Median: 50, P99: 99, Max: 100}, s.take())
	assert.Equal(t, Spread{}, s.take(), "what was taken is gone")
}

// The longest pause is of the collections since the last report, and a report with none says so.
func TestRateReporterSaysTheLongestPauseOfTheSecond(t *testing.T) {
	stats := runtime.MemStats{}
	r := rateReporter{readMemStats: func(m *runtime.MemStats) { *m = stats }}

	count, longest := r.collections()
	assert.Zero(t, count)
	assert.Zero(t, longest)

	// Three collections, the second of them the longest, at 0.2, 1.5, and 0.5 ms
	stats.NumGC = 3
	stats.PauseNs[0], stats.PauseNs[1], stats.PauseNs[2] = 200_000, 1_500_000, 500_000
	count, longest = r.collections()
	assert.Equal(t, 3, count)
	assert.InDelta(t, 1.5, longest, 1e-9)

	// Only those after the last report count: one of 0.1 ms, though a longer one was before it
	stats.NumGC = 4
	stats.PauseNs[3] = 100_000
	count, longest = r.collections()
	assert.Equal(t, 1, count)
	assert.InDelta(t, 0.1, longest, 1e-9)

	// The runtime keeps the last 256, which wrap around the ring
	stats.NumGC = 4 + 300
	for i := range stats.PauseNs {
		stats.PauseNs[i] = 1000
	}
	stats.PauseNs[(4+300-1)%256] = 9_000_000
	count, longest = r.collections()
	assert.Equal(t, 300, count)
	assert.InDelta(t, 9, longest, 1e-9)
}
