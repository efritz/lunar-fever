package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// carrier returns a player in the middle of room A of the test map, facing up the screen,
// with their inventory.
func carrier(t *testing.T, ctx *World) (entity.Entity, *InventoryComponent) {
	t.Helper()

	player := CreatePlayer(ctx, maps.TileCenter(4, 3))
	inventory, ok := ctx.InventoryComponentManager.GetComponent(player)
	require.True(t, ok)

	return player, inventory
}

func TestPickUpTakesAnObjectOutOfTheWorld(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	object := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	require.True(t, ok)
	bodies := len(ctx.PhysicsCollection.Entities())

	require.True(t, PickUp(ctx, player, object))

	assert.Equal(t, []entity.Entity{object}, inventory.Items)
	assert.True(t, objectComponent.Carried)
	assert.Equal(t, player, objectComponent.Carrier)
	assert.False(t, ctx.PhysicsComponentManager.HasComponent(object), "a carried object has no body")
	assert.Len(t, ctx.PhysicsCollection.Entities(), bodies-1)
	assert.Equal(t, []entity.Entity{object}, ctx.ObjectCollection.Entities(), "it is still an object")

	assert.False(t, PickUp(ctx, player, object), "it is already carried")
	assert.Len(t, inventory.Items, 1)
}

func TestPickUpIsRefused(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	assert.False(t, PickUp(ctx, player, ctx.EntityManager.Create()), "not an object")

	object := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	assert.False(t, PickUp(ctx, ctx.EntityManager.Create(), object), "nothing to carry it in")

	for range InventoryCapacity {
		require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))
	}
	require.True(t, inventory.Full())
	assert.False(t, CanPickUp(ctx, player, object))
	assert.False(t, PickUp(ctx, player, object), "no room")
	assert.Len(t, inventory.Items, InventoryCapacity)

	require.True(t, Drop(ctx, player))
	Damage(ctx, player, 1000)
	system := newHealthSystem(ctx)
	system.onEntityDamaged(EntityDamagedEvent{player})
	assert.False(t, PickUp(ctx, player, object), "the dead pick nothing up")
}

func TestDropSetsTheLastObjectDownAhead(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	assert.False(t, Drop(ctx, player), "nothing is carried")

	first := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	second := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 5))
	require.True(t, PickUp(ctx, player, first))
	require.True(t, PickUp(ctx, player, second))

	// Facing right, the object goes down to the right of the player, clear of them
	playerPhysics.Body.SetOrient(walking.Facing(math.Vector{X: 1}))
	require.True(t, Drop(ctx, player))

	assert.Equal(t, []entity.Entity{first}, inventory.Items, "the one picked up last goes first")

	secondComponent, ok := ctx.ObjectComponentManager.GetComponent(second)
	require.True(t, ok)
	assert.False(t, secondComponent.Carried)

	secondPhysics, ok := ctx.PhysicsComponentManager.GetComponent(second)
	require.True(t, ok)
	at := secondPhysics.Body.Position
	assert.InDelta(t, playerPhysics.Body.Position.Y, at.Y, 0.001)
	assert.InDelta(t, playerPhysics.Body.Position.X+constants.AgentRadius+dropGap+ObjectHalfSize, at.X, 0.001)
	assert.False(t, secondPhysics.Body.CoverBound().Intersects(playerPhysics.Body.CoverBound()))

	// It can be found and picked up again from where it lies
	target, ok := InteractableInReach(ctx, playerPhysics.Body.Position)
	require.True(t, ok)
	assert.Equal(t, Interactable{Kind: InteractableObject, Position: at, Object: second}, target)

	// The next has nowhere to go while the first lies there
	assert.False(t, Drop(ctx, player), "something is in the way")
	assert.Len(t, inventory.Items, 1)
}

func TestNothingIsSetDownThroughAWall(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	// Against the wall between rooms A and B of the test map, facing it
	player := CreatePlayer(ctx, v(6*64-constants.AgentRadius-4, 64+32))
	playerPhysics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))

	playerPhysics.Body.SetOrient(walking.Facing(math.Vector{X: 1}))
	ctx.BodyIndex.Refresh()
	_, ok = DropSpot(ctx, player)
	assert.False(t, ok)
	assert.False(t, Drop(ctx, player))

	// With their back to it there is room
	playerPhysics.Body.SetOrient(walking.Facing(math.Vector{X: -1}))
	assert.True(t, Drop(ctx, player))
}

func TestADriverSetsNothingDown(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))
	rover := CreateRover(ctx, maps.TileCenter(4, 3))
	require.True(t, EnterRover(ctx, player, rover))

	assert.False(t, Drop(ctx, player))
}

func TestAnObjectIsSomethingToWorkAt(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	object := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, Interactable{Kind: InteractableObject, Position: maps.TileCenter(4, 4), Object: object}, target)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: true}}, Choices(ctx, player, target))
	assert.Equal(t, "Take", ActionPickUp.Label())

	_, ok = InteractableInReach(ctx, maps.TileCenter(4, 1))
	assert.False(t, ok, "out of reach")

	require.True(t, Interact(ctx, player, target, ActionPickUp))
	assert.Equal(t, []entity.Entity{object}, inventory.Items)

	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "an object that is carried is not there to be worked at")
	assert.False(t, Interact(ctx, player, target, ActionPickUp))
}

func TestTakeIsDisabledForAScientistWithNoRoom(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	for range InventoryCapacity {
		require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))
	}
	CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: false}}, Choices(ctx, player, target))
	assert.False(t, Interact(ctx, player, target, ActionPickUp))
}
