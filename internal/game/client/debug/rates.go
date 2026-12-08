package debug

import (
	"fmt"
	"io"
	"os"

	"github.com/efritz/lunar-fever/internal/engine/window"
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

// Report writes the rate: updates and frames a second, how long a frame took on average, how
// many times the sprite batch drew for each, and how the time was spread so that a hitch is
// seen: the median, 99th percentile, and longest time between frames, the median and 99th
// percentile of what an update cost, and the share of a frame that the game's thread and the
// graphics card each took (a dash for the card until a query has been read), and how many
// collections of the garbage collector there were and the longest that stopped the game. A report
// with no frames is not written.
func (l *RatesLine) Report(rates window.Rates) {
	if l == nil || rates.Frames <= 0 {
		return
	}

	gpu := "-"
	if rates.GPUMs >= 0 {
		gpu = fmt.Sprintf("%.1f", rates.GPUMs)
	}

	l.written = true
	fmt.Fprintf(
		l.out, "\r\x1b[K%.0f ups   %.0f fps (%.2f ms a frame)   %.1f draws a frame   frame %.1f, p99 %.1f, max %.1f ms   update %.2f, p99 %.2f ms   cpu %.1f ms   gpu %s ms   gc %d, pause %.2f ms",
		rates.Updates, rates.Frames, 1000/rates.Frames, rates.DrawsPerFrame,
		rates.Frame.Median, rates.Frame.P99, rates.Frame.Max,
		rates.Update.Median, rates.Update.P99,
		rates.CPUMs, gpu, rates.GCs, rates.GCPauseMs,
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
