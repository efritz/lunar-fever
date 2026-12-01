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
		{"on shows a display", []string{"on fps"}, client.DebugRates, "showing fps"},
		{"on shows several", []string{"on fps breach"}, client.DebugRates | client.DebugBreach, "showing fps, breach"},
		{"on shows a set", []string{"on decompression"}, client.DebugRooms | client.DebugPressure | client.DebugBreach, "showing rooms, pressure, breach"},
		{"off hides a display of a set", []string{"on decompression", "off breach"}, client.DebugRooms | client.DebugPressure, "showing rooms, pressure"},
		{"off hides the last", []string{"on fps", "off fps"}, 0, "showing nothing"},
		{"a name alone flips it", []string{"fps", "breach", "fps"}, client.DebugBreach, "showing breach"},
		{"toggle shows a set shown in part", []string{"on breach", "toggle decompression"}, client.DebugRooms | client.DebugPressure | client.DebugBreach, "showing rooms, pressure, breach"},
		{"toggle hides a set shown in full", []string{"on decompression fps", "toggle decompression"}, client.DebugRates, "showing fps"},
		{"only hides every other", []string{"on all", "only fps"}, client.DebugRates, "showing fps"},
		{"case and space do not matter", []string{"  ON   Fps "}, client.DebugRates, "showing fps"},
		{"an unknown name changes nothing", []string{"on fps", "on breach nope"}, client.DebugRates, `no display or set is called "nope": list names them`},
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
	overlay.Show(client.DebugColliders | client.DebugNavmesh | client.DebugRooms | client.DebugPressure | client.DebugBreach)

	list := execute(&overlay, "list")
	assert.Contains(t, list, "[x] collision")
	assert.Contains(t, list, "[ ] fps")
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
	terminal := NewTerminal(strings.NewReader("on fps\nlist\n"), &out, nil)

	// The reader closes the channel at the end of the input, so ranging over it reads all.
	var lines []string
	for line := range terminal.lines {
		lines = append(lines, line)
	}

	assert.Equal(t, []string{"on fps", "list"}, lines)
	assert.Contains(t, out.String(), "help")
}

// A line of feedback is sent by the terminal and is not handed to a game.
func TestTerminalSendsFeedback(t *testing.T) {
	var out bytes.Buffer
	var sent []string
	send := func(text string) error {
		sent = append(sent, text)
		if text == "lost" {
			return assert.AnError
		}

		return nil
	}

	terminal := NewTerminal(strings.NewReader("Feedback  The doors are SLOW \non fps\nfeedback\nfeedback lost\nfeedbacks\n"), &out, send)

	var lines []string
	for line := range terminal.lines {
		lines = append(lines, line)
	}

	assert.Equal(t, []string{"on fps", "feedbacks"}, lines)
	assert.Equal(t, []string{"The doors are SLOW", "lost"}, sent)
	assert.Contains(t, out.String(), "feedback sent, thank you")
	assert.Contains(t, out.String(), "feedback what?")
	assert.Contains(t, out.String(), "feedback not sent: ")
}

func TestTerminalWithNowhereToSendFeedback(t *testing.T) {
	var out bytes.Buffer
	terminal := NewTerminal(strings.NewReader("feedback hello\n"), &out, nil)

	for range terminal.lines {
	}

	assert.Contains(t, out.String(), "feedback not sent: there is nowhere to send it from here")
}
