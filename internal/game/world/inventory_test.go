package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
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

	assert.Equal(t, []entity.Entity{object}, inventory.Items())
	assert.True(t, objectComponent.Carried)
	assert.False(t, ctx.PhysicsComponentManager.HasComponent(object), "a carried object has no body")
	assert.Len(t, ctx.PhysicsCollection.Entities(), bodies-1)
	assert.Equal(t, []entity.Entity{object}, ctx.ObjectCollection.Entities(), "it is still an object")

	assert.False(t, PickUp(ctx, player, object), "it is already carried")
	assert.Len(t, inventory.Items(), 1)
}

func TestPickUpIsRefused(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	assert.False(t, PickUp(ctx, player, ctx.EntityManager.Create()), "not an object")

	object := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	assert.False(t, PickUp(ctx, ctx.EntityManager.Create(), object), "nothing to carry it in")

	for range ctx.Tuning.Body.InventoryCapacity {
		require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))
	}
	require.True(t, ctx.InventoryFull(inventory))
	assert.False(t, CanPickUp(ctx, player, object))
	assert.False(t, PickUp(ctx, player, object), "no room")
	assert.Len(t, inventory.Items(), ctx.Tuning.Body.InventoryCapacity)

	require.True(t, Drop(ctx, player))
	Damage(ctx, player, 1000)
	health := newHealthSystem(ctx)
	health.onEntityDamaged(EntityDamagedEvent{player})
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

	assert.Equal(t, []entity.Entity{first}, inventory.Items(), "the one picked up last goes first")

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
	assert.Equal(t, Interactable{Kind: InteractableObject, Position: at, Entity: second}, target)

	// The next has nowhere to go while the first lies there
	assert.False(t, Drop(ctx, player), "something is in the way")
	assert.Len(t, inventory.Items(), 1)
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
	assert.Equal(t, Interactable{Kind: InteractableObject, Position: maps.TileCenter(4, 4), Entity: object}, target)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: true}, {Action: ActionArm, Enabled: true}, {Action: ActionLoad, Enabled: false}}, Choices(ctx, player, target))
	assert.Equal(t, "Take", ActionPickUp.Label())

	_, ok = InteractableInReach(ctx, maps.TileCenter(4, 1))
	assert.False(t, ok, "out of reach")

	require.True(t, Interact(ctx, player, target, ActionPickUp))
	assert.Equal(t, []entity.Entity{object}, inventory.Items())

	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "an object that is carried is not there to be worked at")
	assert.False(t, Interact(ctx, player, target, ActionPickUp))
}

func TestTakeIsDisabledForAScientistWithNoRoom(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	for range ctx.Tuning.Body.InventoryCapacity {
		require.True(t, PickUp(ctx, player, CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))))
	}
	CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: false}, {Action: ActionArm, Enabled: true}, {Action: ActionLoad, Enabled: false}}, Choices(ctx, player, target))
	assert.False(t, Interact(ctx, player, target, ActionPickUp))
}

// otherScientist returns a scientist who is not the player, standing beside the carrier of
// the test map, with health and an inventory as an npc has.
func otherScientist(ctx *World) entity.Entity {
	scientist := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(scientist, constants.KindScientist)

	body := NewScientistBody()
	body.Position = maps.TileCenter(4, 4)
	ctx.PhysicsComponentManager.AddComponent(scientist, &physics.PhysicsComponent{Body: body})
	ctx.HealthComponentManager.AddComponent(scientist, &HealthComponent{Health: 100, MaxHealth: 100})
	ctx.InventoryComponentManager.AddComponent(scientist, &InventoryComponent{})
	ctx.InteractionComponentManager.AddComponent(scientist, &InteractionComponent{})

	return scientist
}

// fallenCarrier returns a scientist lying dead beside the carrier of the test map, with the
// given number of charges on it.
func fallenCarrier(t *testing.T, ctx *World, charges int) entity.Entity {
	t.Helper()

	fallen := otherScientist(ctx)
	for range charges {
		_, ok := CreateCarriedObject(ctx, ObjectCharge, fallen)
		require.True(t, ok)
	}

	system.Init(NewHealthSystem(ctx))
	Damage(ctx, fallen, 1000)
	require.True(t, ctx.Fallen(fallen))

	return fallen
}

func TestCreateCarriedObject(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	object, ok := CreateCarriedObject(ctx, ObjectCharge, player)
	require.True(t, ok)
	assert.Equal(t, []entity.Entity{object}, inventory.Items())
	assert.False(t, ctx.PhysicsComponentManager.HasComponent(object))

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	require.True(t, ok)
	assert.Equal(t, &ObjectComponent{Kind: ObjectCharge, Carried: true}, objectComponent)

	// It is set down like one that was picked up
	require.True(t, Drop(ctx, player))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(object))

	for range ctx.Tuning.Body.InventoryCapacity {
		_, ok := CreateCarriedObject(ctx, ObjectCharge, player)
		require.True(t, ok)
	}
	_, ok = CreateCarriedObject(ctx, ObjectCharge, player)
	assert.False(t, ok, "no room")
	_, ok = CreateCarriedObject(ctx, ObjectCharge, ctx.EntityManager.Create())
	assert.False(t, ok, "nothing to carry it in")
	assert.Len(t, ctx.ObjectCollection.Entities(), 1+ctx.Tuning.Body.InventoryCapacity)
}

func TestLootTakesWhatAFallenScientistCarried(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)
	fallen := fallenCarrier(t, ctx, 2)

	carried, ok := ctx.InventoryComponentManager.GetComponent(fallen)
	require.True(t, ok)
	items := append([]entity.Entity{}, carried.Items()...)

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, InteractableFallen, target.Kind)
	assert.Equal(t, fallen, target.Entity)
	assert.Equal(t, []Choice{{Action: ActionLoot, Enabled: true}}, Choices(ctx, player, target))
	assert.Equal(t, "Loot", ActionLoot.Label())

	require.True(t, Interact(ctx, player, target, ActionLoot))

	assert.Equal(t, items, inventory.Items(), "in the order they were carried")
	assert.Empty(t, carried.Items())
	for _, object := range items {
		objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
		require.True(t, ok)
		assert.True(t, objectComponent.Carried)
	}

	_, ok = InteractableFor(ctx, player)
	assert.False(t, ok, "a fallen scientist with nothing on them is nothing to work at")
	assert.False(t, Loot(ctx, player, fallen))
}

func TestLootLeavesWhatDoesNotFit(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)
	fallen := fallenCarrier(t, ctx, 3)

	for range ctx.Tuning.Body.InventoryCapacity - 2 {
		_, ok := CreateCarriedObject(ctx, ObjectCharge, player)
		require.True(t, ok)
	}

	carried, ok := ctx.InventoryComponentManager.GetComponent(fallen)
	require.True(t, ok)
	last := carried.Items()[2]

	require.True(t, Loot(ctx, player, fallen))
	assert.True(t, ctx.InventoryFull(inventory))
	assert.Equal(t, []entity.Entity{last}, carried.Carried(), "the last of them stays")
	assert.Equal(t, 2, carried.IndexOf(last), "where it was")

	// With no room there is still something to work at, which cannot be done
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionLoot, Enabled: false}}, Choices(ctx, player, target))
	assert.False(t, Loot(ctx, player, fallen))

	require.True(t, Drop(ctx, player))
	assert.True(t, CanLoot(ctx, player, fallen))
}

func TestOnlyTheFallenAreLooted(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	// One who is up, with something on them
	other := otherScientist(ctx)
	_, ok := CreateCarriedObject(ctx, ObjectCharge, other)
	require.True(t, ok)

	assert.False(t, CanLoot(ctx, player, other))
	assert.False(t, Loot(ctx, player, other))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, InteractableScientist, target.Kind, "one who is up is offered to be infected, and not looted")

	assert.False(t, CanLoot(ctx, player, player), "nobody loots themselves")

	// The dead loot nobody
	fallen := fallenCarrier(t, ctx, 1)
	assert.True(t, CanLoot(ctx, player, fallen))
	Damage(ctx, player, 1000)
	assert.False(t, CanLoot(ctx, player, fallen))
}

// An inventory is places and not a stack: what is put down leaves the others where they are, and
// what is picked up goes in the first place that is empty.
func TestAnInventoryIsPlacesAndNotAStack(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)
	first, _ := CreateCarriedObject(ctx, ObjectCase, player)
	second, _ := CreateCarriedObject(ctx, ObjectCharge, player)
	third, _ := CreateCarriedObject(ctx, ObjectCanister, player)
	assert.Equal(t, []entity.Entity{first, second, third}, inventory.Items())

	require.True(t, DropObject(ctx, player, second))
	assert.Equal(t, []entity.Entity{first, {}, third}, inventory.Items(), "the others did not move")
	assert.Equal(t, 2, inventory.Count())
	assert.Equal(t, []entity.Entity{first, third}, inventory.Carried())

	// The next that is picked up takes the place that was left
	next := CreateObject(ctx, ObjectKeycard, maps.TileCenter(4, 4))
	require.True(t, PickUp(ctx, player, next))
	assert.Equal(t, []entity.Entity{first, next, third}, inventory.Items())

	// The last place emptied is not kept, and a place past it is the first that is free
	require.True(t, inventory.remove(third))
	assert.Equal(t, []entity.Entity{first, next}, inventory.Items())
	assert.Equal(t, -1, inventory.IndexOf(third))
	assert.Equal(t, -1, inventory.IndexOf(entity.Entity{}), "an empty place is nothing carried")
}
