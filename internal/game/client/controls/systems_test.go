package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDamageKeySystem(t *testing.T) {
	ctx, player := clienttest.GameContext(t)

	s := NewDamageKeySystem(ctx)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(16)
	assert.Equal(t, float32(100), health.Health, "no damage without the key")

	clienttest.Press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(85), health.Health)

	ctx.Keyboard.Update()
	s.Process(16)
	assert.Equal(t, float32(85), health.Health, "holding the key does not repeat the damage")

	clienttest.Release(ctx, glfw.KeyB)
	clienttest.Press(ctx, glfw.KeyB)
	s.Process(16)
	assert.Equal(t, float32(70), health.Health)
}

// openMenu presses the interaction key and runs the system, and returns whether the menu
// came up.
func openMenu(ctx *client.GameContext, s system.System) bool {
	clienttest.Press(ctx, glfw.KeyE)
	s.Process(8)

	return ctx.InteractionMenu.Open()
}

// choose puts the mouse on a point of the world with the key still held, then lets it go.
func choose(ctx *client.GameContext, s system.System, x, y float32) {
	clienttest.Point(ctx, x, y)
	ctx.Keyboard.Update()
	s.Process(8)

	clienttest.Release(ctx, glfw.KeyE)
	s.Process(8)
}

func TestInteractionSystemLocksTheDoorChosenFromTheMenu(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := NewInteractionSystem(ctx)
	door := clienttest.DoorMapDoor

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(8)
	assert.False(t, ctx.InteractionMenu.Open(), "no menu without the key")

	// The menu comes up on the door with the key, and stays up while it is held
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, world.Interactable{Position: math.Vector{X: 128, Y: 96}, Door: door}, ctx.InteractionMenu.Target)
	assert.Equal(t, []world.Choice{{world.ActionLockDoor, true}, {world.ActionUnlockDoor, false}}, ctx.InteractionMenu.Choices)
	assert.Equal(t, -1, ctx.InteractionMenu.Highlighted)

	clienttest.Point(ctx, 128, 56)
	ctx.Keyboard.Update()
	s.Process(8)
	assert.True(t, ctx.InteractionMenu.Open())
	assert.Equal(t, 0, ctx.InteractionMenu.Highlighted, "the mouse is above the middle")
	assert.False(t, ctx.DoorLocked(door), "nothing is done until the key is let go")
	assert.False(t, interaction.Interacting)

	// Letting go does what is highlighted
	clienttest.Release(ctx, glfw.KeyE)
	s.Process(8)
	assert.False(t, ctx.InteractionMenu.Open())
	assert.True(t, ctx.DoorLocked(door))
	assert.True(t, interaction.Interacting, "the player reaches for it")
	assert.Equal(t, int64(interactionCooldown*1000), interaction.CooldownTimer)

	// The reach lasts a single update, and the menu stays down until the player is over it
	s.Process(8)
	assert.False(t, interaction.Interacting)
	assert.False(t, openMenu(ctx, s), "cooling down")
	clienttest.Release(ctx, glfw.KeyE)
	s.Process(int64(interactionCooldown * 1000))

	// The door now offers to be unlocked, in the same place as before
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, []world.Choice{{world.ActionLockDoor, false}, {world.ActionUnlockDoor, true}}, ctx.InteractionMenu.Choices)
	choose(ctx, s, 128, 136)
	assert.False(t, ctx.DoorLocked(door))
	assert.True(t, interaction.Interacting)
}

func TestInteractionSystemDoesNothingWhenNothingIsChosen(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := NewInteractionSystem(ctx)
	door := clienttest.DoorMapDoor

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	// Let go on the middle of the menu
	require.True(t, openMenu(ctx, s))
	choose(ctx, s, 130, 97)
	assert.False(t, ctx.InteractionMenu.Open())
	assert.False(t, ctx.DoorLocked(door))
	assert.False(t, interaction.Interacting)
	assert.LessOrEqual(t, interaction.CooldownTimer, int64(0), "nothing to get over")

	// Let go on a choice that cannot be made: the door is not locked
	require.True(t, openMenu(ctx, s))
	choose(ctx, s, 128, 136)
	assert.False(t, ctx.InteractionMenu.Open())
	assert.False(t, ctx.DoorLocked(door))
	assert.False(t, interaction.Interacting)
}

func TestInteractionMenuNeedsSomethingInReach(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := NewInteractionSystem(ctx)

	physics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	// A player who is carried away from the door loses the menu, and with it the choice
	require.True(t, openMenu(ctx, s))
	clienttest.Point(ctx, 128, 56)
	physics.Body.Position = math.Vector{X: 20, Y: 20}
	ctx.Keyboard.Update()
	s.Process(8)
	assert.False(t, ctx.InteractionMenu.Open())

	clienttest.Release(ctx, glfw.KeyE)
	s.Process(8)
	assert.False(t, ctx.DoorLocked(clienttest.DoorMapDoor))

	assert.False(t, openMenu(ctx, s), "nothing in reach")
	clienttest.Release(ctx, glfw.KeyE)

	// Nor does it come up for a player who is driving the rover, or who has died
	physics.Body.Position = math.Vector{X: 96, Y: 96}
	ctx.ControllingRover = true
	assert.False(t, openMenu(ctx, s))
	clienttest.Release(ctx, glfw.KeyE)
	ctx.ControllingRover = false

	require.True(t, openMenu(ctx, s))
	world.Damage(ctx.World, player, 1000)
	ctx.Keyboard.Update()
	s.Process(8)
	assert.False(t, ctx.InteractionMenu.Open(), "the dead choose nothing")
}

func TestPlayerStandsAndFacesWhatTheMenuIsOpenOn(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	// The mouse is above the player and the door to their right
	clienttest.Point(ctx, 96, 20)
	target, ok := world.InteractableFor(ctx.World, player)
	require.True(t, ok)
	ctx.InteractionMenu.Show(target, world.Choices(ctx.World, target))

	clienttest.Press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity, "the keys do not walk them off")
	assert.InDelta(t, walking.Facing(math.Vector{X: 1}), physics.Body.Orient, 1e-4, "they face the door")

	ctx.InteractionMenu.Close()
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Y, float32(0))
	assert.InDelta(t, walking.Facing(math.Vector{Y: -1}), physics.Body.Orient, 1e-4, "and the mouse again")
}
