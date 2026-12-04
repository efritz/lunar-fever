package client_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/stretchr/testify/assert"
)

// Toggle brings back what was up when it last hid the overlay, and everything the first time.
func TestDebugOverlayToggle(t *testing.T) {
	var overlay client.DebugOverlay

	overlay.Toggle()
	assert.True(t, overlay.ShowsAll(client.DebugAll))

	overlay.Only(client.DebugColliders | client.DebugPaths)
	overlay.Toggle()
	assert.False(t, overlay.Shows(client.DebugAll))

	overlay.Toggle()
	assert.True(t, overlay.ShowsAll(client.DebugColliders|client.DebugPaths))
	assert.False(t, overlay.Shows(client.DebugAll&^(client.DebugColliders|client.DebugPaths)))
}

func TestDebugOverlayFlip(t *testing.T) {
	var overlay client.DebugOverlay
	set := client.DebugColliders | client.DebugNavmesh

	overlay.Show(client.DebugNavmesh)
	overlay.Flip(set)
	assert.True(t, overlay.ShowsAll(set), "a set shown in part is shown in full")

	overlay.Flip(set)
	assert.False(t, overlay.Shows(set))
}

// Every display has one name, every name is asked for once, and a set is made of displays.
func TestDebugDisplayNames(t *testing.T) {
	var named client.DebugDisplay
	seen := map[string]bool{}

	for _, display := range client.DebugDisplayNames {
		assert.Zero(t, named&display.Displays, display.Name)
		named |= display.Displays
	}
	assert.Equal(t, client.DebugAll, named)

	for _, table := range [][]client.NamedDebugDisplays{client.DebugDisplayNames, client.DebugDisplaySets} {
		for _, entry := range table {
			assert.False(t, seen[entry.Name], entry.Name)
			seen[entry.Name] = true

			displays, ok := client.LookupDebugDisplays(entry.Name)
			assert.True(t, ok)
			assert.Equal(t, entry.Displays, displays)
			assert.Zero(t, entry.Displays&^client.DebugAll, entry.Name)
		}
	}

	_, ok := client.LookupDebugDisplays("nope")
	assert.False(t, ok)
}
