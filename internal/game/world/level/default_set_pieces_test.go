package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The receiving locker and the terminal of the default map are on free floor, clear of every
// door, rover, charge, and place an npc starts at, so that standing at one is standing at it and
// nothing else, and the level places them without a problem.
func TestDefaultMapLockerAndTerminalStandClearOfEverythingElse(t *testing.T) {
	ctx, level := populatedDefault(t)

	require.Len(t, ctx.Lockers(), len(defaultLockers))
	require.Len(t, ctx.Terminals(), len(defaultTerminals))
	require.NotEmpty(t, ctx.Lockers())
	require.NotEmpty(t, ctx.Terminals())

	var places []maps.Tile
	places = append(places, level.Lockers...)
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
