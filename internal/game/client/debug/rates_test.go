package debug

import (
	"bytes"
	"os"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/stretchr/testify/assert"
)

func TestRatesLineWritesOverItself(t *testing.T) {
	var out bytes.Buffer
	line := NewRatesLine(&out)

	line.Report(window.Rates{
		Updates: 120, Frames: 905, DrawsPerFrame: 4.5,
		Frame: window.Spread{Median: 1.1, P99: 2.4, Max: 31.25}, Update: window.Spread{Median: 0.09, P99: 0.4},
		CPUMs: 0.7, GPUMs: 0.25, GCs: 2, GCPauseMs: 0.054,
	})
	assert.Equal(t, "\r\x1b[K120 ups   905 fps (1.10 ms a frame)   4.5 draws a frame   frame 1.1, p99 2.4, max 31.2 ms   update 0.09, p99 0.40 ms   cpu 0.7 ms   gpu 0.2 ms   gc 2, pause 0.05 ms", out.String())

	out.Reset()
	line.Report(window.Rates{Updates: 120, Frames: 1000, DrawsPerFrame: 4, GPUMs: -1})
	assert.Equal(t, "\r\x1b[K120 ups   1000 fps (1.00 ms a frame)   4.0 draws a frame   frame 0.0, p99 0.0, max 0.0 ms   update 0.00, p99 0.00 ms   cpu 0.0 ms   gpu - ms   gc 0, pause 0.00 ms", out.String(), "no query has been read")

	out.Reset()
	line.Clear()
	assert.Equal(t, "\r\x1b[K", out.String())

	out.Reset()
	line.Clear()
	assert.Empty(t, out.String(), "a line that is not there is not cleared")
}

func TestRatesLineSaysNothingWithoutFrames(t *testing.T) {
	var out bytes.Buffer
	line := NewRatesLine(&out)

	line.Report(window.Rates{})
	line.Clear()
	assert.Empty(t, out.String())
}

func TestRatesLineIsOnlyForATerminal(t *testing.T) {
	// A file is not a terminal, so there is no line to write to it
	file, err := os.CreateTemp(t.TempDir(), "out")
	assert.NoError(t, err)
	defer file.Close()

	line := OpenRatesLine(file)
	assert.Nil(t, line)

	// and the nil line is one that says nothing
	assert.NotPanics(t, func() {
		line.Report(window.Rates{Updates: 120, Frames: 905})
		line.Clear()
	})
}
