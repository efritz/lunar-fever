package debug

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/efritz/lunar-fever/internal/game/client"
)

// panelKey is a key of the panel, whatever bytes the terminal sends for it.
type panelKey int

const (
	keyUp panelKey = iota
	keyDown
	keyToggle
	keyOnly
	keyAll
	keyNone
	keyInterrupt
)

// parseKeys returns the keys in what was read from a terminal in raw mode. An arrow is the
// three bytes of an escape sequence, and what the panel has no use for is left out.
func parseKeys(read []byte) []panelKey {
	var keys []panelKey

	for i := 0; i < len(read); i++ {
		switch read[i] {
		case 0x1b:
			if i+2 < len(read) && read[i+1] == '[' {
				switch read[i+2] {
				case 'A':
					keys = append(keys, keyUp)
				case 'B':
					keys = append(keys, keyDown)
				}

				i += 2
			}
		case 'k':
			keys = append(keys, keyUp)
		case 'j':
			keys = append(keys, keyDown)
		case ' ', '\r', '\n':
			keys = append(keys, keyToggle)
		case 'o':
			keys = append(keys, keyOnly)
		case 'a':
			keys = append(keys, keyAll)
		case 'n':
			keys = append(keys, keyNone)
		case 0x03:
			keys = append(keys, keyInterrupt)
		}
	}

	return keys
}

// panelStyle is how a whole line of the panel is drawn.
type panelStyle int

const (
	stylePlain panelStyle = iota
	styleTitle
	styleDim
	styleShown
	styleCursor
)

// The escape sequences of the panel. A line is styled as a whole, so that it can be cut to
// the width of the terminal before any of them are written.
const (
	ansiReset      = "\x1b[0m"
	ansiClearLine  = "\r\x1b[2K"
	ansiHideCursor = "\x1b[?25l"
	ansiShowCursor = "\x1b[?25h"
)

func (s panelStyle) ansi() string {
	switch s {
	case styleTitle:
		return "\x1b[1m"
	case styleDim:
		return "\x1b[2m"
	case styleShown:
		return "\x1b[32m"
	case styleCursor:
		return "\x1b[7m"
	default:
		return ""
	}
}

// panelLine is one line of the panel.
type panelLine struct {
	text  string
	style panelStyle
}

// panel is the debug overlay as a list in the terminal: every display and set, which are
// shown, and a cursor to flip them with. It draws what the game last reported, and a key
// changes nothing itself: it becomes a line for the console system to run, as if typed.
//
// The goroutine that reads the keys and the game's thread both draw it, so it locks.
type panel struct {
	mu sync.Mutex

	out io.Writer

	// width returns how many columns the terminal has. A line is cut to fit: one that
	// wrapped would be two lines to move back over on the next draw.
	width func() int

	// rows are what the cursor moves over: the displays, and then the sets.
	rows   []client.NamedDebugDisplays
	cursor int

	// shown is what the game last reported, and queued how many lines have been sent to a
	// game that has not run them yet.
	shown  client.DebugDisplay
	queued int

	// rates is how fast the game last said it was going, as a line to show under the rest.
	rates string

	// drawn is how many lines of the terminal the panel takes up, and zero before it has
	// been drawn.
	drawn int
}

func newPanel(out io.Writer, width func() int) *panel {
	rows := append([]client.NamedDebugDisplays{}, client.DebugDisplayNames...)
	rows = append(rows, client.DebugDisplaySets...)

	return &panel{out: out, width: width, rows: rows}
}

// press moves the cursor or returns the line that the key stands for, which is counted as
// queued until the game reports having run it.
func (p *panel) press(key panelKey) string {
	p.mu.Lock()
	defer p.mu.Unlock()

	name := p.rows[p.cursor].Name
	line := ""

	switch key {
	case keyUp:
		p.cursor = (p.cursor + len(p.rows) - 1) % len(p.rows)
	case keyDown:
		p.cursor = (p.cursor + 1) % len(p.rows)
	case keyToggle:
		line = "toggle " + name
	case keyOnly:
		line = "only " + name
	case keyAll:
		line = "on all"
	case keyNone:
		line = "off all"
	}

	if line != "" {
		p.queued++
	}

	return line
}

// dropped takes back a line that press counted and that could not be sent.
func (p *panel) dropped() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.queued--
}

// report is told by the game how many lines it ran and what is shown after them, and draws
// the panel again if that changed anything.
func (p *panel) report(ran int, shown client.DebugDisplay) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if ran == 0 && shown == p.shown {
		return
	}

	p.queued = max(0, p.queued-ran)
	p.shown = shown
	p.drawLocked()
}

// setRates changes the line that says how fast the game is going, and draws the panel again.
// The game says so once a second, so the panel is written no more often than that.
func (p *panel) setRates(rates string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.rates = rates
	p.drawLocked()
}

// draw draws the panel over where it was last drawn.
func (p *panel) draw() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.drawLocked()
}

func (p *panel) drawLocked() {
	lines := p.lines()
	width := p.width()

	var b strings.Builder
	b.WriteString(ansiHideCursor)
	if p.drawn > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", p.drawn)
	}

	// The terminal is in raw mode, where a newline does not return the carriage.
	for _, line := range lines {
		text := []rune(line.text)
		if width > 0 && len(text) > width {
			text = text[:width]
		}

		b.WriteString(ansiClearLine)
		b.WriteString(line.style.ansi())
		b.WriteString(string(text))
		b.WriteString(ansiReset)
		b.WriteString("\r\n")
	}

	p.drawn = len(lines)
	_, _ = io.WriteString(p.out, b.String())
}

// lines returns the panel as it stands. It is the same number of lines every time, which is
// what lets one draw cover the last.
func (p *panel) lines() []panelLine {
	lines := []panelLine{
		{"lunar-fever debug overlay", styleTitle},
		{"", stylePlain},
	}

	for i, row := range p.rows {
		switch i {
		case 0:
			lines = append(lines, panelLine{"displays", styleDim})
		case len(client.DebugDisplayNames):
			lines = append(lines, panelLine{"sets", styleDim})
		}

		mark, style := " ", stylePlain
		if p.shown&row.Displays == row.Displays {
			mark, style = "x", styleShown
		} else if p.shown&row.Displays != 0 {
			mark, style = "~", styleShown
		}

		pointer := " "
		if i == p.cursor {
			pointer, style = ">", styleCursor
		}

		lines = append(lines, panelLine{fmt.Sprintf(" %s [%s] %-14s %s", pointer, mark, row.Name, row.Shows), style})
	}

	status := ""
	if p.queued > 0 {
		status = fmt.Sprintf("%d waiting for a game to run them", p.queued)
	}

	return append(
		lines,
		panelLine{"", stylePlain},
		panelLine{"↑↓ move   space toggle   o only   a all   n none   ^C quit", styleDim},
		panelLine{status, stylePlain},
		panelLine{p.rates, styleTitle},
	)
}
