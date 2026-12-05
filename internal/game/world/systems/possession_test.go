package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The player switches to an infected npc while every system runs. The body that is left
// stands where it was, as an npc with no order, and goes where it is sent from then on; the
// body that is entered goes nowhere unless the player takes it.
func TestTheBodyThePlayerLeavesStandsStillAndIsSentLikeAnNpc(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(3, 2))
	require.True(t, world.Infect(ctx, player))
	other := scene.AddNpc(maps.TileCenter(3, 3))
	require.True(t, world.Infect(ctx, other.Entity))

	playerBody, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	playerBody.Body.LinearVelocity = worldtest.V(0.1, 0)

	scene.Run(100)
	require.True(t, world.Possess(ctx, player, other.Entity))
	left := playerBody.Body.Position

	scene.Run(2000)
	assert.InDelta(t, left.X, playerBody.Body.Position.X, 40, "the body that was left comes to rest near where it was")
	assert.InDelta(t, left.Y, playerBody.Body.Position.Y, 1)
	assert.InDelta(t, 0, playerBody.Body.LinearVelocity.Len(), 0.01)
	assert.Nil(t, other.Path.Target)

	entered := other.Body().Position
	target := maps.TileCenter(3, 1)
	npc.SendTo(ctx, target)
	scene.Run(4000)

	assert.Less(t, playerBody.Body.Position.Sub(target).Len(), left.Sub(target).Len(), "the body that was left walks to where it is sent")
	assert.Equal(t, entered, other.Body().Position, "the body that was entered is not sent")

	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other.Entity, controlled)
}
