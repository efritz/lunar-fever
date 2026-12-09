package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// switchScene is a world with a switch on a doorway and a scientist beside it, in reach.
func switchScene(t *testing.T) (*World, entity.Entity, Interactable) {
	t.Helper()

	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	player := CreatePlayer(ctx, maps.TileCenter(1, 2))
	require.NoError(t, ctx.AddSwitch(switchTile))

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableSwitch, target.Kind)

	return ctx, player, target
}

func moveTo(t *testing.T, ctx *World, scientist entity.Entity, position math.Vector) {
	t.Helper()

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	require.True(t, ok)
	physicsComponent.Body.Position = position
}

func TestInteractRefusesWhatIsOutOfReach(t *testing.T) {
	ctx, player, target := switchScene(t)
	moveTo(t, ctx, player, maps.TileCenter(1, 2).Add(math.Vector{X: 10 * 64}))

	assert.False(t, Interact(ctx, player, target, ActionOpenDoor))
	assert.False(t, ctx.DoorHeld(doorIn))

	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	assert.False(t, interaction.Interacting)
	assert.Zero(t, interaction.CooldownTimer)
}

func TestInteractRefusesATargetThatIsNotWhatIsInReach(t *testing.T) {
	ctx, player, _ := switchScene(t)

	elsewhere := Interactable{Kind: InteractableSwitch, Tile: maps.Tile{Row: 1, Col: 6}}
	assert.False(t, Interact(ctx, player, elsewhere, ActionOpenDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
	assert.False(t, ctx.DoorHeld(doorOut))
}

func TestInteractRefusesAScientistOnCooldownAndAfterItIsCounted(t *testing.T) {
	ctx, player, target := switchScene(t)

	require.True(t, Interact(ctx, player, target, ActionOpenDoor))
	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	assert.True(t, interaction.Interacting)
	assert.Equal(t, ctx.Tuning.Body.InteractionCooldownMs, interaction.CooldownTimer)

	assert.False(t, Interact(ctx, player, target, ActionCloseDoor), "still getting over it")
	assert.True(t, ctx.DoorHeld(doorIn), "the door was left as it was")

	counting := NewInteractionCooldownSystem(ctx)
	counting.Process(ctx.Tuning.Body.InteractionCooldownMs - 1)
	assert.False(t, interaction.Interacting, "the reach lasts the one update")
	assert.False(t, Interact(ctx, player, target, ActionCloseDoor), "a millisecond to go")

	counting.Process(1)
	assert.True(t, Interact(ctx, player, target, ActionCloseDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
}

func TestInteractRefusesADeadScientist(t *testing.T) {
	ctx, player, target := switchScene(t)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)
	health.Health = 0

	assert.False(t, Interact(ctx, player, target, ActionOpenDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
}

func TestInteractRefusesAScientistWithNoInteractionComponent(t *testing.T) {
	ctx, _, target := switchScene(t)
	bystander := createScientist(ctx, maps.TileCenter(1, 2))

	assert.False(t, Interact(ctx, bystander, target, ActionOpenDoor))
	assert.False(t, ctx.DoorHeld(doorIn))
}

func TestInteractDoesNotAskWhetherTheScientistIsStanding(t *testing.T) {
	ctx, player, target := switchScene(t)

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	physicsComponent.Body.LinearVelocity = math.Vector{X: 1}

	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "it is asked when an interaction starts")
	assert.True(t, Interact(ctx, player, target, ActionOpenDoor), "and not when it is applied")
}

func TestTwoScientistsAskingOpenInOneStepOnlyTheFirstIsDone(t *testing.T) {
	ctx, _, target := switchScene(t)

	// Two npcs beside the switch: a scientist that is not infected is offered to the player's body only
	first := createScientist(ctx, maps.TileCenter(1, 2))
	ctx.InteractionComponentManager.AddComponent(first, &InteractionComponent{})
	second := createScientist(ctx, maps.TileCenter(1, 2))
	ctx.InteractionComponentManager.AddComponent(second, &InteractionComponent{})

	assert.True(t, Interact(ctx, first, target, ActionOpenDoor))
	assert.False(t, Interact(ctx, second, target, ActionOpenDoor))

	interaction, _ := ctx.InteractionComponentManager.GetComponent(second)
	assert.Zero(t, interaction.CooldownTimer, "a refusal costs no cooldown")
	assert.False(t, interaction.Interacting)
}

func TestTheCooldownFollowsTheTuning(t *testing.T) {
	ctx, player, target := switchScene(t)
	ctx.Tuning.Body.InteractionCooldownMs = 120

	require.True(t, Interact(ctx, player, target, ActionOpenDoor))
	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	assert.Equal(t, int64(120), interaction.CooldownTimer)
}
