package window

import (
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
	var r rateReporter

	for range 500 {
		r.update(2)
	}

	for i := range 99 {
		_, ok := r.frame(10, rendering.BatchStats{Flushes: 4})
		assert.False(t, ok, "frame %d", i)
	}

	rates, ok := r.frame(10, rendering.BatchStats{Flushes: 8})
	assert.True(t, ok)
	assert.Equal(t, Rates{Updates: 500, Frames: 100, DrawsPerFrame: 4.04}, rates)

	_, ok = r.frame(10, rendering.BatchStats{})
	assert.False(t, ok, "the next second starts again")
}
