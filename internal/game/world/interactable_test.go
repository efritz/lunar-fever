package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInteractableInReachIsTheNearestDoorway(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	target, ok := InteractableInReach(ctx, maps.TileCenter(3, 5))
	require.True(t, ok)
	assert.Equal(t, Interactable{Position: v(384, 224), Edge: doorAB}, target)

	// The same doorway from its other side
	target, ok = InteractableInReach(ctx, maps.TileCenter(3, 6))
	require.True(t, ok)
	assert.Equal(t, doorAB, target.Edge)

	_, ok = InteractableInReach(ctx, maps.TileCenter(3, 2))
	assert.False(t, ok, "out of reach")

	// Between the door into room B and the door down to its corridor, nearer the second
	target, ok = InteractableInReach(ctx, v(8*64+32, 5*64+20))
	require.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 5, Col: 8, Edge: maps.SouthEdge}, target.Edge)
}

func TestInteractableForAsksWhetherTheScientistIsFree(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	player := CreatePlayer(ctx, maps.TileCenter(3, 5))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, doorAB, target.Edge)

	interaction, ok := ctx.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)
	interaction.CooldownTimer = 100
	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "still getting over the last time")

	interaction.CooldownTimer = 0
	Damage(ctx, player, 1000)
	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "dead")

	_, ok = InteractableFor(ctx, ctx.EntityManager.Create())
	assert.False(t, ok, "not a scientist")
}

func TestInteractLocksAndUnlocksADoor(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	player := CreatePlayer(ctx, maps.TileCenter(3, 5))
	target, ok := InteractableInReach(ctx, maps.TileCenter(3, 5))
	require.True(t, ok)

	unlocked := []Choice{{ActionLockDoor, true}, {ActionUnlockDoor, false}}
	locked := []Choice{{ActionLockDoor, false}, {ActionUnlockDoor, true}}
	assert.Equal(t, unlocked, Choices(ctx, entity.Entity{}, target))

	assert.False(t, Interact(ctx, player, target, ActionUnlockDoor), "it is not locked")
	assert.True(t, Interact(ctx, player, target, ActionLockDoor))
	assert.True(t, ctx.DoorLocked(doorAB))
	assert.Equal(t, locked, Choices(ctx, entity.Entity{}, target), "the same actions in the same places")

	assert.False(t, Interact(ctx, player, target, ActionLockDoor), "it is locked already")
	assert.True(t, Interact(ctx, player, target, ActionUnlockDoor))
	assert.False(t, ctx.DoorLocked(doorAB))

	assert.Equal(t, "Lock", ActionLockDoor.Label())
	assert.Equal(t, "Unlock", ActionUnlockDoor.Label())
}
