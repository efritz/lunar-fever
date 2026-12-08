package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAStoreOfSmallObjectsPutsTakesAndRefuses(t *testing.T) {
	store := NewSlotStore(SizeSmall)
	first, second := entity.Entity{ID: 1}, entity.Entity{ID: 2}

	assert.NoError(t, store.Accepts(ObjectCase))
	assert.ErrorContains(t, store.Accepts(ObjectCrate), "too big")

	assert.True(t, store.Free(0, 3))
	assert.False(t, store.Free(3, 3), "past the capacity")
	assert.False(t, store.Free(-1, 3))

	store.Put(2, first)
	store.Put(0, second)
	assert.False(t, store.Free(2, 3), "filled")
	assert.Equal(t, 2, store.Count())
	assert.Equal(t, []entity.Entity{second, first}, store.Held(), "in the order of the slots")
	assert.Equal(t, []Slot{{Object: second, Filled: true}, {}, {Object: first, Filled: true}}, store.Slots(3))

	slot, ok := store.FirstFree(3)
	require.True(t, ok)
	assert.Equal(t, 1, slot)
	_, ok = store.FirstFree(1)
	assert.False(t, ok, "a store of one slot, filled")

	assert.Equal(t, 0, mustFirst(t, store))
	last, ok := store.LastFilled()
	require.True(t, ok)
	assert.Equal(t, 2, last)

	assert.Equal(t, first, store.Take(2))
	assert.False(t, store.Filled(2))
	assert.Equal(t, []Slot{{Object: second, Filled: true}, {}, {}}, store.Slots(3))

	// Lowering the capacity leaves what is past it to be taken out, and not put back
	assert.Len(t, store.Slots(0), 1)
	store.Put(5, first)
	assert.Len(t, store.Slots(3), 6)
	assert.False(t, store.Free(5, 3))
	assert.Equal(t, first, store.Take(5))
}

func mustFirst(t *testing.T, store *SlotStore) int {
	t.Helper()

	slot, ok := store.FirstFilled()
	require.True(t, ok)

	return slot
}

func TestAStoreOfLargeObjectsTakesCratesOnly(t *testing.T) {
	store := NewSlotStore(SizeLarge)

	assert.NoError(t, store.Accepts(ObjectCrate))
	assert.ErrorContains(t, store.Accepts(ObjectCase), "too small")

	_, ok := store.FirstFilled()
	assert.False(t, ok)
	_, ok = store.LastFilled()
	assert.False(t, ok)
}

func TestACloneOfAStoreSharesNothing(t *testing.T) {
	store := NewSlotStore(SizeSmall)
	store.Put(0, entity.Entity{ID: 1})

	clone := store.Clone()
	clone.Take(0)

	assert.True(t, store.Filled(0))
	assert.False(t, clone.Filled(0))
}

// A store that belongs to nothing is a place too: PlacesOf finds an object in it, and the one
// rule of the places can fail, for an object that is in a store and was left on the floor.
func TestPlacesOfFindsAnObjectInAStoreOfItsOwn(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	store := NewSlotStore(SizeSmall)
	number := ctx.AddStore(store)

	object := CreateObject(ctx, ObjectCase, v(100, 100))
	assert.Equal(t, []Place{{Kind: PlaceFloor}}, ctx.PlacesOf(object))

	// Put in the store properly: it has no body and is carried
	require.True(t, ctx.PhysicsComponentManager.HasComponent(object))
	component, _ := ctx.ObjectComponentManager.GetComponent(object)
	component.Carried = true
	ctx.PhysicsComponentManager.RemoveComponent(object)
	store.Put(1, object)

	assert.Equal(t, []Place{{Kind: PlaceStore, Store: number, Slot: 1}}, ctx.PlacesOf(object))
	assert.Equal(t, 1, everyObjectInOnePlace(t, ctx))

	// Put in the store and left on the floor with its body: two places, which the check reports
	other := CreateObject(ctx, ObjectCase, v(200, 100))
	store.Put(2, other)
	assert.Len(t, ctx.PlacesOf(other), 2, "the floor, and the store")

	assert.Len(t, objectsNotInOnePlace(ctx), 1, "the check can fail")
}

func TestACrateInACargoAreaIsInOnePlaceAndOnTheFloorInOneAfter(t *testing.T) {
	ctx, scientist, rover, crate := cargoScene(t)
	CreateCarriedObject(ctx, ObjectCase, scientist)

	assert.Equal(t, []Place{{Kind: PlaceFloor}}, ctx.PlacesOf(crate))
	require.True(t, Load(ctx, scientist, crate, rover))
	assert.Equal(t, []Place{{Kind: PlaceCargo, Holder: rover, Slot: 0}}, ctx.PlacesOf(crate))
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx), "the crate and the case")

	require.True(t, Unload(ctx, scientist, rover))
	assert.Equal(t, []Place{{Kind: PlaceFloor}}, ctx.PlacesOf(crate))
	assert.Equal(t, 2, everyObjectInOnePlace(t, ctx), "the crate and the case")
}
