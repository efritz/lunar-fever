package debug

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBayAsksTheRoverDoorAtTheMouseToOpenAndShut(t *testing.T) {
	c := cheating(t, 128, 96)
	assert.Equal(t, "no rover door near the mouse", say(t, c, "bay"))

	require.NoError(t, c.World.AddRoverDoor(maps.Tile{Row: 1, Col: 1}))
	assert.Equal(t, "rover door at row 1 column 1: shut", say(t, c, "bay"))
	assert.False(t, c.World.DoorHeld(clienttest.DoorMapDoor))

	say(t, c, "bay open")
	assert.True(t, c.World.DoorHeld(clienttest.DoorMapDoor), "asked to open, as its switch asks")

	say(t, c, "bay close")
	assert.False(t, c.World.DoorHeld(clienttest.DoorMapDoor))

	assert.Equal(t, "bay takes nothing, open, or close", say(t, c, "bay jump"))

	assert.True(t, world.SetDoorLocked(c.World, clienttest.DoorMapDoor, true))
	assert.Contains(t, say(t, c, "bay open"), "cannot do that")
}

func TestBayChangesTheGameAndNeedsTheCheats(t *testing.T) {
	c := commandsOver(t, 128, 96)
	require.NoError(t, c.World.AddRoverDoor(maps.Tile{Row: 1, Col: 1}))

	assert.Contains(t, say(t, c, "bay open"), "needs the cheats display")
	assert.False(t, c.World.DoorHeld(clienttest.DoorMapDoor))
}
