package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestARoomThatIsNewHasAState(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	// New floor beside the closet, walled off from it, is a room the states were not made for.
	ctx.TileMap.AddFloor(13, 1)
	ctx.TileMap.SetEdge(12, 1, maps.SouthEdge, maps.EdgeWall)
	require.Empty(t, ctx.Rooms.Update(ctx.TileMap))

	room := ctx.Rooms.At(13, 1)
	require.Equal(t, rooms.ID(5), room)
	assert.InDelta(t, 1, ctx.RoomState(room).Pressure, 0.001)

	require.True(t, Breach(ctx, 12, 1, maps.SouthEdge))
	assert.InDelta(t, 1, ctx.RoomState(2).Pressure, 0.001)
}
