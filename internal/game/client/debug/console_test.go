package debug

import (
	"bytes"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/stretchr/testify/assert"
)

func TestExecute(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lines []string
		shown client.DebugDisplay
		reply string
	}{
		{"on shows a display", []string{"on collision"}, client.DebugColliders, "showing collision"},
		{"on shows several", []string{"on collision breach"}, client.DebugColliders | client.DebugBreach, "showing collision, breach"},
		{"on shows a set", []string{"on decompression"}, client.DebugRooms | client.DebugPressure | client.DebugBreach, "showing rooms, pressure, breach"},
		{"off hides a display of a set", []string{"on decompression", "off breach"}, client.DebugRooms | client.DebugPressure, "showing rooms, pressure"},
		{"off hides the last", []string{"on collision", "off collision"}, 0, "showing nothing"},
		{"a name alone flips it", []string{"collision", "breach", "collision"}, client.DebugBreach, "showing breach"},
		{"toggle shows a set shown in part", []string{"on breach", "toggle decompression"}, client.DebugRooms | client.DebugPressure | client.DebugBreach, "showing rooms, pressure, breach"},
		{"toggle hides a set shown in full", []string{"on decompression collision", "toggle decompression"}, client.DebugColliders, "showing collision"},
		{"only hides every other", []string{"on all", "only collision"}, client.DebugColliders, "showing collision"},
		{"case and space do not matter", []string{"  ON   Collision "}, client.DebugColliders, "showing collision"},
		{"an unknown name changes nothing", []string{"on collision", "on breach nope"}, client.DebugColliders, `no display or set is called "nope": list names them`},
		{"an unknown first word is an unknown name", []string{"nope collision"}, 0, `no display or set is called "nope": list names them`},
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
	overlay.Show(client.DebugNavmesh | client.DebugRooms | client.DebugPressure | client.DebugBreach)

	list := execute(&overlay, "list")
	assert.Contains(t, list, "[x] navmesh")
	assert.Contains(t, list, "[ ] collision")
	assert.Contains(t, list, "[~] pathfinding")
	assert.Contains(t, list, "[x] decompression")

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

	lines <- "on decompression"
	lines <- "off breach"
	s.Process(8)
	assert.True(t, ctx.Debug.Shows(client.DebugRooms))
	assert.False(t, ctx.Debug.Shows(client.DebugBreach))
	assert.Equal(t, "showing rooms, pressure, breach\nshowing rooms, pressure\n", out.String())

	// The end of the input leaves the game as it was
	close(lines)
	s.Process(8)
	s.Process(8)
	assert.True(t, ctx.Debug.Shows(client.DebugRooms))
}

// A game that was handed no terminal runs no commands.
func TestConsoleSystemWithoutATerminal(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	assert.NotPanics(t, func() { NewConsoleSystem(ctx, nil).Process(8) })
}

func TestTerminalReadsLines(t *testing.T) {
	var out bytes.Buffer
	terminal := NewTerminal(strings.NewReader("on collision\nlist\n"), &out)

	// The reader closes the channel at the end of the input, so ranging over it reads all.
	var lines []string
	for line := range terminal.lines {
		lines = append(lines, line)
	}

	assert.Equal(t, []string{"on collision", "list"}, lines)
	assert.Contains(t, out.String(), "help")
}
