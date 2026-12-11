package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each bay has a rover door of five doors and two switches, one inside and one on the apron, and
// each switch is paired with its own bay's doorway and no neighbor's.
func TestDefaultMapBayDoorsEachHaveTheirOwnSwitches(t *testing.T) {
	ctx, level := populatedDefault(t)

	require.Len(t, ctx.RoverDoors(), len(defaultBayCols))
	require.Len(t, ctx.Switches(), 2*len(defaultBayCols))

	for i, middle := range defaultBayCols {
		door, ok := ctx.RoverDoorOf(maps.EdgeRef{Row: defaultBayDoorRow, Col: middle, Edge: maps.SouthEdge})
		require.True(t, ok, "bay %d has a rover door", i)
		assert.Len(t, door.Doors, 5)
		assert.Equal(t, middle, maps.TileAt(level.Rovers[i]).Col, "the rover of bay %d is in the middle of it", i)

		first := maps.EdgeRef{Row: defaultBayDoorRow, Col: middle - 2, Edge: maps.SouthEdge}
		paired := 0
		for _, candidate := range ctx.Switches() {
			if candidate.Door == first {
				paired++
			}
		}
		assert.Equal(t, 2, paired, "two switches are paired with the doorway of bay %d", i)
	}
}

// The receiving locker and the terminal of the default map are on free floor, clear of every
// door, rover, charge, and place an npc starts at, so that standing at one is standing at it and
// nothing else, and the level places them without a problem.
func TestDefaultMapLockerAndTerminalStandClearOfEverythingElse(t *testing.T) {
	ctx, level := populatedDefault(t)

	require.Len(t, ctx.Lockers(), len(defaultLockers)+len(defaultRacks))
	require.Len(t, ctx.Terminals(), len(defaultTerminals))
	require.NotEmpty(t, ctx.Lockers())
	require.NotEmpty(t, ctx.Terminals())

	var places []maps.Tile
	places = append(places, level.Lockers...)
	places = append(places, level.Racks...)
	places = append(places, level.Terminals...)

	for _, tile := range places {
		at := maps.TileCenter(tile.Row, tile.Col)
		target, ok := world.InteractableInReach(ctx, at)
		require.True(t, ok)
		assert.Equal(t, tile, target.Tile, "the one thing at (%d, %d) is itself", tile.Row, tile.Col)

		for _, spawn := range level.Npcs {
			assert.GreaterOrEqual(t, spawn.Position.Sub(at).Len(), float32(constants.TileSize), "an npc starts near (%d, %d)", tile.Row, tile.Col)
		}
		for _, object := range level.Objects {
			assert.GreaterOrEqual(t, object.Position.Sub(at).Len(), float32(constants.TileSize))
		}
		for _, rover := range level.Rovers {
			assert.GreaterOrEqual(t, rover.Sub(at).Len(), float32(constants.TileSize))
		}
		assert.GreaterOrEqual(t, level.Player.Sub(at).Len(), float32(constants.TileSize))
	}
}

// The default level has two robots, each on floor that no fixture covers, in a room it may sweep, and
// a tile or more from everyone else who starts there.
func TestDefaultLevelHasTwoRobotsInTheOpen(t *testing.T) {
	ctx, level := populatedDefault(t)

	require.Len(t, ctx.RobotCollection.Entities(), 2)
	for _, at := range level.Robots {
		tile := maps.TileAt(at)
		assert.True(t, ctx.TileMap.CanHoldItem(tile.Row, tile.Col), "a robot starts on free floor at (%d, %d)", tile.Row, tile.Col)
		assert.False(t, ctx.IsAirLockRoom(ctx.Rooms.At(tile.Row, tile.Col)))

		for _, spawn := range level.Npcs {
			assert.GreaterOrEqual(t, spawn.Position.Sub(at).Len(), float32(constants.TileSize), "an npc starts near the robot at (%d, %d)", tile.Row, tile.Col)
		}
		assert.GreaterOrEqual(t, level.Player.Sub(at).Len(), float32(constants.TileSize))
	}
}
