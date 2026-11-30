package debug

import (
	"bytes"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecute(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lines []string
		shown client.DebugDisplay
		reply string
	}{
		{"on shows a display", []string{"on fps"}, client.DebugRates, "showing fps"},
		{"on shows several", []string{"on fps health"}, client.DebugRates | client.DebugHealth, "showing fps, health"},
		{"on shows a set", []string{"on bodies"}, client.DebugColliders | client.DebugHealth, "showing collision, health"},
		{"off hides a display of a set", []string{"on bodies", "off health"}, client.DebugColliders, "showing collision"},
		{"off hides the last", []string{"on fps", "off fps"}, 0, "showing nothing"},
		{"a name alone flips it", []string{"fps", "health", "fps"}, client.DebugHealth, "showing health"},
		{"toggle shows a set shown in part", []string{"on health", "toggle bodies"}, client.DebugColliders | client.DebugHealth, "showing collision, health"},
		{"toggle hides a set shown in full", []string{"on bodies fps", "toggle bodies"}, client.DebugRates, "showing fps"},
		{"only hides every other", []string{"on all", "only fps"}, client.DebugRates, "showing fps"},
		{"case and space do not matter", []string{"  ON   Fps "}, client.DebugRates, "showing fps"},
		{"an unknown name changes nothing", []string{"on fps", "on health nope"}, client.DebugRates, `no display or set is called "nope": list names them`},
		{"an unknown first word is an unknown name", []string{"nope fps"}, 0, `no display or set is called "nope": list names them`},
		{"a command with no names", []string{"on"}, 0, "on what? list names the displays and sets"},
		{"an empty line", []string{""}, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var overlay client.DebugOverlay
			var reply string
			for _, line := range tc.lines {
				reply = execute(&overlay, line)
			}

			var want client.DebugOverlay
			want.Show(tc.shown)
			assert.Equal(t, want.ShowsAll(client.DebugAll), overlay.ShowsAll(client.DebugAll))
			for _, named := range client.DebugDisplayNames {
				assert.Equal(t, want.Shows(named.Displays), overlay.Shows(named.Displays), named.Name)
			}
			assert.Equal(t, tc.reply, reply)
		})
	}
}

func TestExecuteListMarksWhatIsShown(t *testing.T) {
	var overlay client.DebugOverlay
	overlay.Show(client.DebugColliders | client.DebugHealth | client.DebugNavmesh)

	list := execute(&overlay, "list")
	assert.Contains(t, list, "[x] collision")
	assert.Contains(t, list, "[ ] fps")
	assert.Contains(t, list, "[x] bodies")
	assert.Contains(t, list, "[~] pathfinding")
	assert.Contains(t, list, "[ ] decompression")

	for _, table := range [][]client.NamedDebugDisplays{client.DebugDisplayNames, client.DebugDisplaySets} {
		for _, named := range table {
			assert.Contains(t, list, named.Name)
		}
	}
}

// The system runs every line typed since the last update, in order, and waits for none.
func TestConsoleSystemRunsWhatWasTyped(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)

	lines := make(chan string, terminalBacklog)
	var out bytes.Buffer
	s := NewConsoleSystem(ctx, &Terminal{lines: lines, out: &out})

	s.Process(8)
	assert.Empty(t, out.String())

	lines <- "on bodies"
	lines <- "off health"
	s.Process(8)
	assert.True(t, ctx.Debug.Shows(client.DebugColliders))
	assert.False(t, ctx.Debug.Shows(client.DebugHealth))
	assert.Equal(t, "showing collision, health\nshowing collision\n", out.String())

	// The end of the input leaves the game as it was
	close(lines)
	s.Process(8)
	s.Process(8)
	assert.True(t, ctx.Debug.Shows(client.DebugColliders))
}

// A game that was handed no terminal runs no commands.
func TestConsoleSystemWithoutATerminal(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	assert.NotPanics(t, func() { NewConsoleSystem(ctx, nil).Process(8) })
}

func TestTerminalReadsLines(t *testing.T) {
	var out bytes.Buffer
	terminal := NewTerminal(strings.NewReader("on fps\nlist\n"), &out)

	// The reader closes the channel at the end of the input, so ranging over it reads all.
	var lines []string
	for line := range terminal.lines {
		lines = append(lines, line)
	}

	assert.Equal(t, []string{"on fps", "list"}, lines)
	assert.Contains(t, out.String(), "help")
}

func TestHealthBar(t *testing.T) {
	bounds := math.Rect{Min: math.Vector{X: 100, Y: 200}, Max: math.Vector{X: 140, Y: 240}}

	whole, left := healthBar(bounds, 25, 100)
	require.Equal(t, healthBarWidth, whole.Width())
	assert.Equal(t, bounds.Center().X, whole.Center().X)
	assert.Less(t, whole.Max.Y, bounds.Min.Y, "the bar floats above the body")
	assert.Equal(t, whole.Min, left.Min)
	assert.InDelta(t, healthBarWidth/4, left.Width(), 0.001)

	_, full := healthBar(bounds, 150, 100)
	assert.Equal(t, healthBarWidth, full.Width())

	_, empty := healthBar(bounds, -5, 100)
	assert.Zero(t, empty.Width())

	_, none := healthBar(bounds, 10, 0)
	assert.Zero(t, none.Width())
}
