package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var rackTile = maps.Tile{Row: 1, Col: 9}

// A rack holds suits and nothing else, has the slots the tuning gives it, and is called a suit
// rack, and a suit in exactly one of the floor, an inventory, a locker, and a rack.
func TestARackTakesSuitsAndNothingElse(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddRack(rackTile))
	assert.Error(t, ctx.AddLocker(rackTile), "a rack and a locker do not share a tile")

	target := Interactable{Kind: InteractableLocker, Tile: rackTile}
	assert.Equal(t, "Suit rack", NameOf(ctx, target))
	assert.Len(t, ctx.LockerSlots(rackTile), ctx.Tuning.Fixtures.RackCapacity)

	assert.False(t, ctx.Stock(rackTile, ObjectCase), "a case does not hang on a rack")
	for i := 0; i < ctx.Tuning.Fixtures.RackCapacity; i++ {
		require.True(t, ctx.Stock(rackTile, ObjectSuit))
	}
	assert.False(t, ctx.Stock(rackTile, ObjectSuit), "the rack is full")

	for _, object := range ctx.LockerHolds(rackTile) {
		require.Len(t, ctx.PlacesOf(object), 1)
		assert.Equal(t, PlaceLocker, ctx.PlacesOf(object)[0].Kind)
	}
}

// A suit that is taken from a rack is carried, and a suit worn and sealed that is hung on one is
// taken off, and open.
func TestASuitIsTakenFromARackAndHungOnItWornAndSealed(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddRack(rackTile))
	require.True(t, ctx.Stock(rackTile, ObjectSuit))

	player := CreatePlayer(ctx, maps.TileCenter(rackTile.Row, rackTile.Col-1))
	require.True(t, Retrieve(ctx, player, rackTile))
	assert.Empty(t, ctx.LockerHolds(rackTile))

	suit := carriedBy(t, ctx, player)[0]
	require.True(t, PutOn(ctx, player, suit))
	require.True(t, SealHelmet(ctx, player))
	require.True(t, Sealed(ctx, player))

	require.True(t, Stow(ctx, player, rackTile))
	assert.Equal(t, 1, len(ctx.LockerHolds(rackTile)))
	_, wears := WearsSuit(ctx, player)
	assert.False(t, wears, "a suit hung up is not worn")
	assert.False(t, Sealed(ctx, player))
}

// What is carried last and is not a suit is not put on a rack, for an npc that is told no slot.
func TestNothingButASuitIsPutOnARack(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddRack(rackTile))

	player := CreatePlayer(ctx, maps.TileCenter(rackTile.Row, rackTile.Col-1))
	item := CreateObject(ctx, ObjectCase, maps.TileCenter(rackTile.Row, rackTile.Col-1))
	require.True(t, PickUp(ctx, player, item))

	assert.False(t, CanStow(ctx, player, rackTile))
	assert.False(t, Stow(ctx, player, rackTile))
	assert.False(t, CanStowAt(ctx, player, rackTile, item, 0))
}

// A host puts a suit on at the rack in one step, from the ring's reach, and not where it already
// wears one, and only a rack offers it.
func TestAHostPutsASuitOnAtTheRack(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddRack(rackTile))
	locker := maps.Tile{Row: 1, Col: 6}
	require.NoError(t, ctx.AddLocker(locker))
	require.True(t, ctx.Stock(rackTile, ObjectSuit))
	require.True(t, ctx.Stock(rackTile, ObjectSuit))

	player := CreatePlayer(ctx, maps.TileCenter(rackTile.Row, rackTile.Col-1))
	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	require.Equal(t, InteractableLocker, target.Kind)

	assert.True(t, ctx.IsRack(rackTile))
	assert.False(t, ctx.IsRack(locker))
	assert.False(t, SuitUpFrom(ctx, player, locker, 0), "a locker has no suit")

	require.True(t, InteractAtSlot(ctx, player, target, ActionPutOn, 1, entity.Entity{}))
	_, wears := WearsSuit(ctx, player)
	assert.True(t, wears)
	assert.Len(t, ctx.LockerHolds(rackTile), 1, "the suit of the slot was taken")
	assert.False(t, Sealed(ctx, player), "it goes on with the helmet open")

	assert.False(t, CanSuitUpFrom(ctx, player, rackTile, 0), "a suit is worn already")
	assert.False(t, SuitUpFrom(ctx, player, rackTile, 0))
	assert.Len(t, ctx.LockerHolds(rackTile), 1, "and nothing was taken")
}

// An npc that is told no slot puts on the suit of the first full one.
func TestAnNpcPutsOnTheFirstSuitOfARack(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddRack(rackTile))
	require.True(t, ctx.StockAt(rackTile, ObjectSuit, 2))

	CreatePlayer(ctx, maps.TileCenter(9, 3))
	other := otherScientist(ctx)
	moveTo(t, ctx, other, maps.TileCenter(rackTile.Row, rackTile.Col-1))

	target, ok := InteractableFor(ctx, other)
	require.True(t, ok)
	require.True(t, Interact(ctx, other, target, ActionPutOn))

	_, wears := WearsSuit(ctx, other)
	assert.True(t, wears)
	assert.Empty(t, ctx.LockerHolds(rackTile))
}

// carriedBy returns what a scientist carries.
func carriedBy(t *testing.T, ctx *World, scientist entity.Entity) []entity.Entity {
	t.Helper()

	inventory, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	require.True(t, ok)

	return inventory.Carried()
}
