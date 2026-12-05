package debug

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRatesLineWritesOverItself(t *testing.T) {
	var out bytes.Buffer
	line := NewRatesLine(&out)

	line.Report(120, 905, 4.5)
	assert.Equal(t, "\r\x1b[K120 ups   905 fps (1.10 ms a frame)   4.5 draws a frame", out.String())

	out.Reset()
	line.Report(120, 1000, 4)
	assert.Equal(t, "\r\x1b[K120 ups   1000 fps (1.00 ms a frame)   4.0 draws a frame", out.String())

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

	line.Report(0, 0, 0)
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
		line.Report(120, 905, 4)
		line.Clear()
	})
}
