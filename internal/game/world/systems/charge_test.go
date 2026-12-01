package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A charge is armed beside the hull along the top of room A of the test map, under the wall
// above the top left tile of the room. Nothing happens for as long as its fuse runs. Then
// the wall is a hole, the charge is gone, and the room loses its air through the hole.
func TestAnArmedChargeBreachesTheHullWhenItsFuseRunsOut(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	room := ctx.Rooms.At(1, 1)
	charge := world.CreateObject(ctx, world.ObjectCharge, worldtest.V(64+32, 64+12))
	require.True(t, world.Arm(ctx, charge))

	scene.Run(world.ChargeFuseMs - 100)
	require.Empty(t, ctx.Breaches(), "the fuse is still running")
	require.True(t, ctx.ObjectComponentManager.HasComponent(charge))
	require.InDelta(t, 1, ctx.RoomState(room).Pressure, 0.0001)

	scene.Run(200)
	require.Len(t, ctx.Breaches(), 1)
	assert.Equal(t, maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}, ctx.Breaches()[0].EdgeRef)
	assert.Empty(t, ctx.ObjectCollection.Entities(), "the charge is spent")
	require.Len(t, ctx.Rooms.Openings(), 1)
	assert.Len(t, ctx.Bursts, 1, "the air is on its way out")

	scene.Run(10000)
	assert.Zero(t, ctx.RoomState(room).Pressure, "and has gone")

	// The hole a charge leaves is one that can be sealed
	require.True(t, world.Seal(ctx, ctx.Breaches()[0].EdgeRef))
	assert.Empty(t, ctx.Rooms.Openings())
}
