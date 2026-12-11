package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func inventoryPlace(slot int) ItemPlace { return ItemPlace{Box: BoxInventory, Slot: slot} }
func lockerPlace(slot int) ItemPlace    { return ItemPlace{Box: BoxLocker, Tile: lockerTile, Slot: slot} }

func TestAnItemIsMovedToAFreePlaceOfTheInventoryAndTheOthersStay(t *testing.T) {
	ctx, player := testWorld(t)
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	first, _ := CreateCarriedObject(ctx, ObjectCase, player)
	second, _ := CreateCarriedObject(ctx, ObjectCharge, player)

	require.True(t, MoveItem(ctx, player, inventoryPlace(0), inventoryPlace(3)))
	assert.Equal(t, []entity.Entity{{}, second, {}, first}, inventory.Items())

	assert.False(t, MoveItem(ctx, player, inventoryPlace(0), inventoryPlace(2)), "nothing is in the first place")
	assert.False(t, MoveItem(ctx, player, inventoryPlace(3), inventoryPlace(3)), "it is where it is")
	assert.False(t, MoveItem(ctx, player, inventoryPlace(3), inventoryPlace(ctx.Tuning.Body.InventoryCapacity)), "there is no such place")
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx))
}

func TestTwoItemsOfAnInventoryChangePlaces(t *testing.T) {
	ctx, player := testWorld(t)
	inventory, _ := ctx.InventoryComponentManager.GetComponent(player)
	first, _ := CreateCarriedObject(ctx, ObjectCase, player)
	second, _ := CreateCarriedObject(ctx, ObjectCharge, player)

	require.True(t, MoveItem(ctx, player, inventoryPlace(0), inventoryPlace(1)))
	assert.Equal(t, []entity.Entity{second, first}, inventory.Items())
}

func TestAnItemMovesBetweenTheInventoryAndALockerToAPlaceThatIsChosen(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	player, inventory := carrier(t, ctx)
	first, _ := CreateCarriedObject(ctx, ObjectCase, player)
	second, _ := CreateCarriedObject(ctx, ObjectCharge, player)

	require.True(t, MoveItem(ctx, player, inventoryPlace(1), lockerPlace(5)))
	assert.Equal(t, []entity.Entity{first}, inventory.Items())
	assert.Equal(t, []Place{{Kind: PlaceLocker, Tile: lockerTile, Slot: 5}}, ctx.PlacesOf(second))

	// And back, to the place of the inventory that is chosen and not the first free one
	require.True(t, MoveItem(ctx, player, lockerPlace(5), inventoryPlace(3)))
	assert.Equal(t, []entity.Entity{first, {}, {}, second}, inventory.Items())
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx))

	// Two of a locker change places, and one goes to a free place of it
	require.True(t, MoveItem(ctx, player, inventoryPlace(0), lockerPlace(0)))
	require.True(t, MoveItem(ctx, player, inventoryPlace(3), lockerPlace(1)))
	require.True(t, MoveItem(ctx, player, lockerPlace(0), lockerPlace(1)))
	assert.Equal(t, []Place{{Kind: PlaceLocker, Tile: lockerTile, Slot: 1}}, ctx.PlacesOf(first))
	assert.Equal(t, []Place{{Kind: PlaceLocker, Tile: lockerTile, Slot: 0}}, ctx.PlacesOf(second))

	// An inventory and a locker do not trade two objects, which would take a place of the one to
	// put the other in
	third, _ := CreateCarriedObject(ctx, ObjectCanister, player)
	_ = third
	assert.False(t, MoveItem(ctx, player, inventoryPlace(0), lockerPlace(0)))
}

func TestACrateStaysInTheCargoAreaOfItsRover(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	require.True(t, Load(ctx, scientist, crate, rover))

	cargo := func(slot int) ItemPlace { return ItemPlace{Box: BoxCargo, Rover: rover, Slot: slot} }
	require.True(t, MoveItem(ctx, scientist, cargo(0), cargo(1)))
	assert.Equal(t, []Place{{Kind: PlaceCargo, Holder: rover, Slot: 1}}, ctx.PlacesOf(crate))

	assert.False(t, MoveItem(ctx, scientist, cargo(1), inventoryPlace(0)), "a crate is too big to carry")
	assert.False(t, MoveItem(ctx, scientist, cargo(1), cargo(2)), "there are two places")
}

func TestAWornSuitHungInALockerThroughAMoveIsTakenOff(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))
	player, _ := carrier(t, ctx)
	suit, _ := CreateCarriedObject(ctx, ObjectSuit, player)
	require.True(t, PutOn(ctx, player, suit))

	require.True(t, MoveItem(ctx, player, inventoryPlace(0), lockerPlace(0)))
	component, _ := ctx.ObjectComponentManager.GetComponent(suit)
	assert.False(t, component.Worn)
}
