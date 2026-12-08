package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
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
	assert.Equal(t, float32(100), health.Health, "no damage while the cheats are hidden")

	ctx.Debug.Show(client.DebugCheats)
	ctx.Keyboard.Update()
	clienttest.Release(ctx, glfw.KeyB)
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

func TestPoisonKeySystemReleasesAPuffUnderTheMouse(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	s := NewPoisonKeySystem(ctx)

	clienttest.Point(ctx, 120, 80)
	s.Process(16)
	assert.Zero(t, ctx.Motes.Count(motes.Poison), "no poison without the key")

	clienttest.Press(ctx, glfw.KeyV)
	s.Process(16)
	assert.Zero(t, ctx.Motes.Count(motes.Poison), "no poison while the cheats are hidden")

	ctx.Debug.Show(client.DebugCheats)
	clienttest.Release(ctx, glfw.KeyV)
	clienttest.Press(ctx, glfw.KeyV)
	s.Process(16)
	require.Equal(t, poisonPuff, ctx.Motes.Count(motes.Poison))

	point := ctx.Camera.Unproject(math.Vector{X: 120, Y: 80})
	for _, mote := range ctx.Motes.All() {
		assert.Equal(t, motes.Poison, mote.Kind)
		assert.Equal(t, point, mote.Pos)
	}

	ctx.Keyboard.Update()
	s.Process(16)
	assert.Equal(t, poisonPuff, ctx.Motes.Count(motes.Poison), "holding the key does not release more")

	clienttest.Release(ctx, glfw.KeyV)
	clienttest.Press(ctx, glfw.KeyV)
	s.Process(16)
	assert.Equal(t, 2*poisonPuff, ctx.Motes.Count(motes.Poison))
}

// countingSystem is the interaction system run as it is in the game: after the world has
// counted the cooldown down, which the system leaves to it.
type countingSystem struct {
	cooldown, interaction system.System
}

func newInteractionSystem(ctx *client.GameContext) system.System {
	return countingSystem{world.NewInteractionCooldownSystem(ctx.World), NewInteractionSystem(ctx)}
}

func (s countingSystem) Process(elapsedMs int64) {
	s.cooldown.Process(elapsedMs)
	s.interaction.Process(elapsedMs)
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
	s := newInteractionSystem(ctx)
	door := clienttest.DoorMapDoor

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(8)
	assert.False(t, ctx.InteractionMenu.Open(), "no menu without the key")

	// The menu comes up on the door with the key, and stays up while it is held
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, world.Interactable{Position: math.Vector{X: 128, Y: 96}, Edge: door}, ctx.InteractionMenu.Target)
	assert.Equal(t, []world.Choice{{world.ActionLockDoor, true}, {world.ActionUnlockDoor, false}, {world.ActionOpenDoor, false}, {world.ActionCloseDoor, false}, {world.ActionOverrideDoor, false}}, ctx.InteractionMenu.Choices)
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
	assert.Equal(t, ctx.Tuning.Body.InteractionCooldownMs, interaction.CooldownTimer)

	// The reach lasts a single update, and the menu stays down until the player is over it
	s.Process(8)
	assert.False(t, interaction.Interacting)
	assert.False(t, openMenu(ctx, s), "cooling down")
	clienttest.Release(ctx, glfw.KeyE)
	s.Process(ctx.Tuning.Body.InteractionCooldownMs)

	// The door now offers to be unlocked, in the same place as before
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, []world.Choice{{world.ActionLockDoor, false}, {world.ActionUnlockDoor, true}, {world.ActionOpenDoor, false}, {world.ActionCloseDoor, false}, {world.ActionOverrideDoor, false}}, ctx.InteractionMenu.Choices)
	choose(ctx, s, 168, 96)
	assert.False(t, ctx.DoorLocked(door))
	assert.True(t, interaction.Interacting)
}

func TestInteractionSystemDoesNothingWhenNothingIsChosen(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := newInteractionSystem(ctx)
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
	choose(ctx, s, 168, 96)
	assert.False(t, ctx.InteractionMenu.Open())
	assert.False(t, ctx.DoorLocked(door))
	assert.False(t, interaction.Interacting)
}

func TestInteractionMenuNeedsSomethingInReach(t *testing.T) {
	ctx, player := clienttest.DoorGameContext(t)
	s := newInteractionSystem(ctx)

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

	// Nor does it stay up for a player who has died
	physics.Body.Position = math.Vector{X: 96, Y: 96}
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
	ctx.InteractionMenu.Show(target, world.Choices(ctx.World, player, target))

	clienttest.Press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity, "the keys do not walk them off")
	assert.InDelta(t, walking.Facing(math.Vector{X: 1}), physics.Body.Orient, 1e-4, "they face the door")

	ctx.InteractionMenu.Close()
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Y, float32(0))
	assert.InDelta(t, walking.Facing(math.Vector{Y: -1}), physics.Body.Orient, 1e-4, "and the mouse again")
}

// The player gets into the rover from the menu and out of it again, and the menu stays on
// the rover as it rolls.
func TestPlayerEntersAndExitsTheRoverFromTheMenu(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	rover := world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})
	s := newInteractionSystem(ctx)
	rovers := world.NewRoverSystem(ctx.World)

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)
	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)

	assert.False(t, openMenu(ctx, s), "the rover is out of reach")
	clienttest.Release(ctx, glfw.KeyE)

	// Enter is the first choice, at the top of the ring, and Exit is the second, at its right
	playerPhysics.Body.Position = math.Vector{X: 280, Y: 400}
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, rover, ctx.InteractionMenu.Target.Entity)
	assert.Equal(t, []world.Choice{{world.ActionEnterRover, true}, {world.ActionExitRover, false}, {world.ActionOpenDoor, false}, {world.ActionCloseDoor, false}, {world.ActionUnload, false}}, ctx.InteractionMenu.Choices)

	choose(ctx, s, 440, 400)
	_, driving := world.Driving(ctx.World, player)
	assert.False(t, driving, "Exit does nothing for a player on foot")

	interaction.CooldownTimer = 0
	require.True(t, openMenu(ctx, s))
	choose(ctx, s, 400, 360)
	_, driving = world.Driving(ctx.World, player)
	require.True(t, driving)
	assert.True(t, interaction.Interacting)

	// The menu comes up for a driver whose rover is rolling, with nothing to choose until
	// the rover has stopped, and follows the rover meanwhile
	interaction.CooldownTimer = 0
	roverPhysics.Body.LinearVelocity = math.Vector{Y: -0.3}
	require.True(t, openMenu(ctx, s))
	assert.Equal(t, []world.Choice{{world.ActionEnterRover, false}, {world.ActionExitRover, false}, {world.ActionOpenDoor, false}, {world.ActionCloseDoor, false}, {world.ActionUnload, false}}, ctx.InteractionMenu.Choices)

	roverPhysics.Body.Position = math.Vector{X: 400, Y: 300}
	roverPhysics.Body.LinearVelocity = math.Vector{}
	rovers.Process(8)
	clienttest.Point(ctx, 460, 300)
	ctx.Keyboard.Update()
	s.Process(8)
	require.True(t, ctx.InteractionMenu.Open())
	assert.Equal(t, math.Vector{X: 400, Y: 300}, ctx.InteractionMenu.Target.Position)
	assert.Equal(t, 1, ctx.InteractionMenu.Highlighted)
	assert.True(t, ctx.InteractionMenu.Choices[1].Enabled, "it has stopped")

	clienttest.Release(ctx, glfw.KeyE)
	s.Process(8)
	_, driving = world.Driving(ctx.World, player)
	assert.False(t, driving)
	assert.False(t, ctx.InteractionMenu.Open())
	assert.Less(t, playerPhysics.Body.Position.X, float32(400-69), "the player stands beside it")
}
