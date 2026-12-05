package debug

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// RatesLine is how the game reports how fast it is going: one line on the terminal it was
// started in, written over itself each time the engine says (window.Config.OnRates). It is
// there to read the true rate, which nothing is drawn in the window for. It reads nothing and
// changes nothing of the terminal, which is never put in raw mode.
//
// Only a terminal is written to. A pipe or a file would be buried by a line a second.
type RatesLine struct {
	out     io.Writer
	written bool
}

// OpenRatesLine returns the line for the given file, which says nothing unless the file is a
// terminal. The nil line is one that says nothing too.
func OpenRatesLine(out *os.File) *RatesLine {
	if !term.IsTerminal(int(out.Fd())) {
		return nil
	}

	return NewRatesLine(out)
}

// NewRatesLine returns a line that writes to out, whatever out is.
func NewRatesLine(out io.Writer) *RatesLine {
	return &RatesLine{out: out}
}

// Report writes the rate: updates and frames a second, how long a frame took on average,
// and how many times the sprite batch drew for each. A report with no frames is not written.
func (l *RatesLine) Report(updates, frames, drawsPerFrame float64) {
	if l == nil || frames <= 0 {
		return
	}

	l.written = true
	fmt.Fprintf(
		l.out, "\r\x1b[K%.0f ups   %.0f fps (%.2f ms a frame)   %.1f draws a frame",
		updates, frames, 1000/frames, drawsPerFrame,
	)
}

// Clear takes the line off the terminal, so that what is printed after the game is not
// printed after it. It does nothing if no line was written.
func (l *RatesLine) Clear() {
	if l != nil && l.written {
		fmt.Fprint(l.out, "\r\x1b[K")
		l.written = false
	}
}
