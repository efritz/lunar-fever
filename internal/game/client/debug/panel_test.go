package debug

import (
	"bytes"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseKeys(t *testing.T) {
	assert.Equal(t, []panelKey{keyUp, keyDown, keyDown, keyUp}, parseKeys([]byte("\x1b[A\x1b[Bjk")))
	assert.Equal(t, []panelKey{keyToggle, keyToggle, keyOnly, keyAll, keyNone}, parseKeys([]byte(" \roan")))
	assert.Equal(t, []panelKey{keyInterrupt}, parseKeys([]byte{0x03}))

	// What the panel has no use for is not a key: a letter, an arrow sideways, a lone escape
	assert.Empty(t, parseKeys([]byte("z\x1b[C\x1b")))
}

func testPanel(width int) (*panel, *bytes.Buffer) {
	var out bytes.Buffer
	return newPanel(&out, func() int { return width }), &out
}

// A key is the line it stands for, about the row under the cursor, and the cursor wraps.
func TestPanelPress(t *testing.T) {
	p, _ := testPanel(80)

	assert.Equal(t, "toggle collision", p.press(keyToggle))
	assert.Empty(t, p.press(keyDown))
	assert.Equal(t, "only navmesh", p.press(keyOnly))
	assert.Equal(t, "on all", p.press(keyAll))
	assert.Equal(t, "off all", p.press(keyNone))

	assert.Empty(t, p.press(keyUp))
	assert.Empty(t, p.press(keyUp))
	assert.Equal(t, "toggle decompression", p.press(keyToggle), "up from the first row is the last, a set")
	assert.Empty(t, p.press(keyDown))
	assert.Equal(t, "toggle collision", p.press(keyToggle))
}

// Every line a key can stand for is one the console runs.
func TestPanelLinesAreCommands(t *testing.T) {
	p, _ := testPanel(80)

	for range p.rows {
		for _, key := range []panelKey{keyToggle, keyOnly, keyAll, keyNone} {
			var overlay client.DebugOverlay
			assert.True(t, strings.HasPrefix(execute(&overlay, p.press(key)), "showing"))
		}

		p.press(keyDown)
	}
}

func plainLines(p *panel) []string {
	var texts []string
	for _, line := range p.lines() {
		texts = append(texts, line.text)
	}

	return texts
}

func TestPanelLines(t *testing.T) {
	p, _ := testPanel(80)
	p.report(0, client.DebugNavmesh|client.DebugRooms|client.DebugPressure|client.DebugBreach)
	p.press(keyDown)

	lines := plainLines(p)
	text := strings.Join(lines, "\n")
	assert.Contains(t, text, "   [ ] collision ")
	assert.Contains(t, text, " > [x] navmesh ")
	assert.Contains(t, text, "   [~] pathfinding ")
	assert.Contains(t, text, "   [x] decompression ")

	// The panel is as many lines whatever it shows, or a draw would not cover the last
	p.press(keyToggle)
	assert.Len(t, plainLines(p), len(lines))
	assert.Contains(t, strings.Join(plainLines(p), "\n"), "1 waiting for a game")
}

// Lines are counted until the game says it ran them, and one that was dropped is not.
func TestPanelCountsWhatIsQueued(t *testing.T) {
	p, _ := testPanel(80)

	p.press(keyToggle)
	p.press(keyToggle)
	p.press(keyToggle)
	p.dropped()
	assert.Equal(t, 2, p.queued)

	p.report(2, client.DebugColliders)
	assert.Zero(t, p.queued)
	assert.Equal(t, client.DebugColliders, p.shown)
}

func TestPanelDraw(t *testing.T) {
	p, out := testPanel(12)

	p.draw()
	first := out.String()
	assert.NotContains(t, first, "\x1b[19A", "nothing to move back over on the first draw")
	assert.Equal(t, len(p.lines()), strings.Count(first, "\r\n"))
	assert.Contains(t, first, "lunar-fever \x1b[0m", "a line is cut to the width of the terminal")

	out.Reset()
	p.draw()
	assert.True(t, strings.HasPrefix(out.String(), ansiHideCursor+"\x1b[19A"), "the next draw starts where the last did")

	// A report that changes nothing draws nothing
	out.Reset()
	p.report(0, 0)
	assert.Empty(t, out.String())

	p.report(0, client.DebugColliders)
	assert.NotEmpty(t, out.String())
}

// With a panel the console answers no line: the panel shows what it did, and what p did.
func TestConsoleSystemReportsToThePanel(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)

	lines := make(chan string, terminalBacklog)
	p, out := testPanel(80)
	s := NewConsoleSystem(ctx, &Terminal{lines: lines, out: out, panel: p})

	lines <- p.press(keyToggle)
	require.Equal(t, 1, p.queued)

	s.Process(8)
	assert.Zero(t, p.queued)
	assert.Equal(t, client.DebugColliders, p.shown)
	assert.NotContains(t, out.String(), "showing")

	ctx.Debug.Toggle()
	s.Process(8)
	assert.Zero(t, p.shown)
}

// The game says how fast it is going and the panel writes it under the rest, over the one
// before, so that it is a line that changes and not a log.
func TestPanelShowsHowFastTheGameGoes(t *testing.T) {
	p, out := testPanel(80)
	terminal := &Terminal{panel: p, out: out}

	terminal.Rates(120, 905, 4.5)

	lines := plainLines(p)
	assert.Equal(t, "120 ups   905 fps (1.10 ms a frame)   4.5 draws a frame", lines[len(lines)-1])

	out.Reset()
	terminal.Rates(120, 1000, 4)
	assert.Contains(t, out.String(), "1000 fps (1.00 ms a frame)")
	assert.NotContains(t, out.String(), "905 fps", "drawn over the last, not after it")
}

// Without a panel, or a game, there is nowhere to write it, and no frames is no rate.
func TestRatesAreWrittenOnlyWhereThereIsAPanel(t *testing.T) {
	var out bytes.Buffer

	var none *Terminal
	none.Rates(1, 1, 1)

	NewTerminal(strings.NewReader(""), &out).Rates(120, 905, 4)
	assert.NotContains(t, out.String(), "fps", "lines are typed and answered here, and a line a second would bury them")

	p, panelOut := testPanel(80)
	(&Terminal{panel: p, out: panelOut}).Rates(0, 0, 0)
	assert.Empty(t, panelOut.String())
}
