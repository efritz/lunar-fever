package world_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The ends of the vent of these tests: a tile of room A and a tile of room B of the test map,
// which a shut door is all that otherwise joins.
var (
	ventInA = maps.Tile{Row: 2, Col: 4}
	ventInB = maps.Tile{Row: 2, Col: 7}
)

func TestAVentIsTwoFloorTilesAndNothingElse(t *testing.T) {
	ctx := worldtest.NewTestMapScene().World

	assert.ErrorAs(t, ctx.AddVent(ventInA, ventInA), &world.VentProblem{}, "one tile")
	assert.ErrorAs(t, ctx.AddVent(ventInA, maps.Tile{Row: 0, Col: 0}), &world.VentProblem{}, "not floor")
	assert.Empty(t, ctx.Vents())
	assert.Empty(t, ctx.Ducts())

	require.NoError(t, ctx.AddVent(ventInA, ventInB))
	assert.Equal(t, []world.Vent{{Ends: [2]maps.Tile{ventInA, ventInB}}}, ctx.Vents())
	require.Len(t, ctx.Ducts(), 1)

	assert.NoError(t, ctx.AddVent(maps.Tile{Row: 1, Col: 1}, maps.Tile{Row: 4, Col: 4}), "both ends in one room does nothing")
}

func TestAVentPassesAirBetweenRoomsThatADoorShutsApart(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	require.NoError(t, ctx.AddVent(ventInA, ventInB))

	roomA, roomB := ctx.Rooms.At(ventInA.Row, ventInA.Col), ctx.Rooms.At(ventInB.Row, ventInB.Col)
	require.NotEqual(t, roomA, roomB)
	breachHullOfRoomA(t, ctx)
	require.Len(t, ctx.Bursts, 1)

	scene.Run(3000)

	assert.Less(t, ctx.RoomState(roomB).Pressure, float32(0.9), "room B gives air to the room that is open to the outside")
}
