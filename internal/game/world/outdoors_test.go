package world_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A room with a hole in its hull that is evacuated before the first update has no air and no
// burst: nothing is pushed toward the hole, and nothing fills the room again.
func TestAnEvacuatedRoomStartsWithNoAirAndNoBurst(t *testing.T) {
	tileMap := maps.NewTestMap()
	tileMap.SetEdge(0, 1, maps.SouthEdge, maps.EdgeOpen)
	scene := worldtest.NewScene(tileMap)
	ctx := scene.World

	body := scene.AddNpc(maps.TileCenter(5, 4)).Body()
	start := body.Position

	require.NoError(t, ctx.Evacuate(maps.Tile{Row: 1, Col: 1}))
	assert.Zero(t, ctx.RoomState(ctx.Rooms.At(1, 1)).Pressure)

	scene.Run(2000)

	assert.Empty(t, ctx.Bursts, "there is no air to carry anyone out")
	assert.Equal(t, start, body.Position)
	assert.Zero(t, ctx.RoomState(ctx.Rooms.At(1, 1)).Pressure, "a room with a hole is not filled again")
	assert.InDelta(t, 1, ctx.RoomState(ctx.Rooms.At(3, 8)).Pressure, 0.001, "the rooms beside it are untouched")
}

// A room that has no hole in its hull would fill again, so it is not outdoors, and a tile
// that is not floor is in no room.
func TestEvacuatingASealedRoomOrNoFloorIsAProblem(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	assert.ErrorAs(t, ctx.Evacuate(maps.Tile{Row: 1, Col: 1}), &world.OutdoorsProblem{})
	assert.ErrorAs(t, ctx.Evacuate(maps.Tile{Row: -3, Col: -3}), &world.OutdoorsProblem{})
	assert.InDelta(t, 1, ctx.RoomState(ctx.Rooms.At(1, 1)).Pressure, 0.001, "nothing was emptied")
}
