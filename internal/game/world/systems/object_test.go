package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An object lies in the middle of the corridor from room B of the test map down to room C,
// which is one tile wide, and an npc is sent through it. The object is light, so the npc
// pushes it along and aside, and gets where it was going.
func TestAnObjectOnTheFloorStopsNobody(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	actor := scene.AddNpc(maps.TileCenter(4, 8))
	object := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(7, 8))
	objectPhysics, ok := ctx.PhysicsComponentManager.GetComponent(object)
	require.True(t, ok)
	start := objectPhysics.Body.Position

	target := maps.TileCenter(10, 8)
	npc.SendTo(ctx, target)
	scene.Run(8000)

	assert.Less(t, actor.Body().Position.Sub(target).Len(), float32(constants.TileSize), "the npc arrived")
	assert.NotEqual(t, start, objectPhysics.Body.Position, "and pushed the object out of its way")
	assert.True(t, ctx.TileMap.GetBit(maps.TileAt(objectPhysics.Body.Position).Row, maps.TileAt(objectPhysics.Body.Position).Col, maps.FloorBit), "which is still on the floor")
}

// A burst of air does not move an object, though it moves a scientist beside it.
func TestABurstLeavesAnObjectWhereItLies(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	actor := scene.AddNpc(maps.TileCenter(2, 1))
	object := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(1, 3))
	objectPhysics, ok := ctx.PhysicsComponentManager.GetComponent(object)
	require.True(t, ok)
	start, actorStart := objectPhysics.Body.Position, actor.Body().Position

	require.True(t, world.Breach(ctx, 0, 1, maps.SouthEdge))
	scene.Run(400)

	assert.NotEqual(t, actorStart, actor.Body().Position)
	assert.Equal(t, start, objectPhysics.Body.Position)
}
