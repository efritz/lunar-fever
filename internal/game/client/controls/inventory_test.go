package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The player takes an object from the menu, which has the one choice all the way round,
// and sets it down again from the menu of the inventory: there is no key that does it.
func TestPlayerTakesAnObjectFromTheMenuAndPutsItDownFromTheInventory(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	interaction := newInteractionSystem(ctx)

	inventory, ok := ctx.InventoryComponentManager.GetComponent(player)
	require.True(t, ok)
	cooldown, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	object := world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 150, Y: 100})

	require.True(t, openMenu(ctx, interaction))
	assert.Equal(t, object, ctx.InteractionMenu.Target.Entity)
	assert.Equal(t, []world.Choice{{Action: world.ActionPickUp, Enabled: true}, {Action: world.ActionArm, Enabled: true}, {Action: world.ActionLoad, Enabled: false}}, ctx.InteractionMenu.Choices)

	// Take is the top half of the ring
	choose(ctx, interaction, 150, 40)
	assert.Equal(t, []entity.Entity{object}, inventory.Items)
	assert.False(t, ctx.PhysicsComponentManager.HasComponent(object))
	assert.False(t, ctx.InteractionMenu.Open())
	assert.Positive(t, cooldown.CooldownTimer, "taking something is an interaction like any other")
	cooldown.CooldownTimer = 0

	// Put down is the third place of the ring of what is carried, which is to the lower left
	clienttest.Press(ctx, glfw.Key1)
	interaction.Process(8)
	require.True(t, ctx.InteractionMenu.Open())
	assert.Equal(t, world.ActionPutDown, ctx.InteractionMenu.Choices[2].Action)

	here := ctx.InteractionMenu.Target.Position
	clienttest.Point(ctx, here.X-50, here.Y+30)
	ctx.Keyboard.Update()
	interaction.Process(8)
	clienttest.Release(ctx, glfw.Key1)
	interaction.Process(8)

	assert.Empty(t, inventory.Items)
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(object))
}

// The player arms a charge that lies on the floor from the radial menu, where Arm is the
// wedge of the ring that is down and to the right.
func TestPlayerArmsAChargeFromTheMenu(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	interaction := newInteractionSystem(ctx)

	object := world.CreateObject(ctx.World, world.ObjectCharge, math.Vector{X: 150, Y: 100})
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	require.True(t, ok)

	require.True(t, openMenu(ctx, interaction))
	choose(ctx, interaction, 202, 130)

	assert.True(t, objectComponent.Armed)
	assert.Equal(t, world.ChargeFuseMs, objectComponent.FuseMs)
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(object), "it stays where it lies")
	assert.False(t, ctx.InteractionMenu.Open())
}
