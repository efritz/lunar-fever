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
