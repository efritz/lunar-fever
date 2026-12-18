package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The body the player leaves is an npc that goes where it is sent, though it was never made
// as one, and the body they enter goes without the order it had.
func TestTheBodyThePlayerLeavesIsAnNpcWithNoOrder(t *testing.T) {
	scene, system := testMovementSystem(t)
	system.Init()
	ctx := scene.ctx

	player := world.CreatePlayer(ctx, v(200, 200))
	require.True(t, world.Infect(ctx, player))
	_, ok := NewComponents(ctx).GetComponent(player)
	require.False(t, ok, "the player has no pathfinding component")

	other := scene.npc
	require.True(t, world.Infect(ctx, other.entity))
	target := v(500, 500)
	other.path.Target = &target

	require.True(t, world.Possess(ctx, player, other.entity))

	left, ok := NewComponents(ctx).GetComponent(player)
	require.True(t, ok, "the body that was left can be steered")
	assert.Nil(t, left.Target)
	assert.Nil(t, other.path.Target, "and the body entered has no order")

	SendTo(ctx, v(300, 300))
	require.NotNil(t, left.Target)
	assert.Equal(t, v(300, 300), *left.Target)
	assert.Nil(t, other.path.Target, "the player's body is not sent")
}

// A body the player leaves stands where it was left, with no order, and keeps the behavior it had.
func TestTheBodyThePlayerLeavesStandsAndKeepsItsBehavior(t *testing.T) {
	scene, system := testMovementSystem(t)
	system.Init()
	ctx := scene.ctx

	player := world.CreatePlayer(ctx, v(200, 200))
	require.True(t, world.Infect(ctx, player))
	other := scene.npc
	other.path.Behavior = BehaviorHold
	require.True(t, world.Infect(ctx, other.entity))

	// A body the level made with a behavior is left with it, and the first body is a reroute
	require.True(t, world.Possess(ctx, player, other.entity))
	first, _ := NewComponents(ctx).GetComponent(player)
	assert.Equal(t, BehaviorReroute, first.Behavior)

	require.True(t, world.Possess(ctx, other.entity, player))
	assert.Equal(t, BehaviorHold, other.path.Behavior, "the body left keeps the behavior it had")
	assert.Nil(t, other.path.Target)

	body, _ := ctx.PhysicsComponentManager.GetComponent(other.entity)
	at := body.Body.Position
	for range 625 {
		system.Process(16)
	}
	assert.Equal(t, at, body.Body.Position, "it stands still for ten seconds")
}
