package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The player takes an object from the menu, which has the one choice all the way round,
// and sets it down again with the drop key.
func TestPlayerTakesAnObjectFromTheMenuAndSetsItDownWithAKey(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	interaction := NewInteractionSystem(ctx)
	drop := NewDropKeySystem(ctx)

	inventory, ok := ctx.InventoryComponentManager.GetComponent(player)
	require.True(t, ok)
	cooldown, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	// Nothing to set down yet
	clienttest.Press(ctx, dropKey)
	drop.Process(8)
	clienttest.Release(ctx, dropKey)
	assert.Empty(t, inventory.Items)

	object := world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 150, Y: 100})

	require.True(t, openMenu(ctx, interaction))
	assert.Equal(t, object, ctx.InteractionMenu.Target.Object)
	assert.Equal(t, []world.Choice{{Action: world.ActionPickUp, Enabled: true}}, ctx.InteractionMenu.Choices)

	// The drop key does nothing while the menu is up
	clienttest.Press(ctx, dropKey)
	drop.Process(8)
	clienttest.Release(ctx, dropKey)

	choose(ctx, interaction, 150, 160)
	assert.Equal(t, []entity.Entity{object}, inventory.Items)
	assert.False(t, ctx.PhysicsComponentManager.HasComponent(object))
	assert.False(t, ctx.InteractionMenu.Open())
	assert.Positive(t, cooldown.CooldownTimer, "taking something is an interaction like any other")

	// The key sets it down once, however long it is held
	clienttest.Press(ctx, dropKey)
	drop.Process(8)
	assert.Empty(t, inventory.Items)
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(object))

	require.True(t, world.PickUp(ctx.World, player, object))
	ctx.Keyboard.Update()
	drop.Process(8)
	assert.Len(t, inventory.Items, 1, "a key that is held is not pressed again")
}
