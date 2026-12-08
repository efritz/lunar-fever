package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// PlaceKind is the sort of place an object can be in.
type PlaceKind int

const (
	// PlaceFloor is the floor: the object has a body, and is not Carried.
	PlaceFloor PlaceKind = iota

	// PlaceInventory is the inventory of a scientist, which Holder is.
	PlaceInventory

	// PlaceLocker is a slot of the receiving locker on Tile.
	PlaceLocker

	// PlaceCargo is a slot of the cargo area of the rover that Holder is.
	PlaceCargo

	// PlaceSuit is the canister fitted to the suit that Holder is.
	PlaceSuit

	// PlaceStore is a slot of a store that was added to the world on its own (AddStore).
	PlaceStore
)

// Place is somewhere an object is: what sort of place, and which of that sort.
type Place struct {
	Kind PlaceKind

	// Holder is the scientist whose inventory it is, or the rover whose cargo it is.
	Holder entity.Entity

	// Tile is the tile of the locker.
	Tile maps.Tile

	// Slot is the slot of a store, and Store which of those added to the world on their own.
	Slot  int
	Store int
}

// AddStore adds a store to the world that belongs to nothing else, as a place for objects to be
// (PlaceStore), and returns its number. A rack of suits is one; so is the store of a test.
func (w *World) AddStore(store *SlotStore) int {
	w.stores = append(w.stores, store)
	return len(w.stores) - 1
}

// PlacesOf returns every place that claims an object, which is one for every object: **an
// object is in exactly one of the floor, an inventory, a slot of a locker, a slot of a cargo
// area, and a slot of a store**. It asks the world for its places and does not name them one
// by one, so that a place that is added adds itself here and a test of the rule (the helper of
// the tests) needs no change. The places are in a fixed order.
func (w *World) PlacesOf(object entity.Entity) []Place {
	var places []Place

	if _, ok := w.PhysicsComponentManager.GetComponent(object); ok {
		if objectComponent, ok := w.ObjectComponentManager.GetComponent(object); ok && !objectComponent.Carried {
			places = append(places, Place{Kind: PlaceFloor})
		}
	}

	var holders []entity.Entity
	for _, scientist := range append(slices.Clone(w.PlayerCollection.Entities()), w.ScientistCollection.Entities()...) {
		if !slices.Contains(holders, scientist) {
			holders = append(holders, scientist)
		}
	}

	for _, holder := range holders {
		if inventoryComponent, ok := w.InventoryComponentManager.GetComponent(holder); ok && slices.Contains(inventoryComponent.Items, object) {
			places = append(places, Place{Kind: PlaceInventory, Holder: holder})
		}
	}

	for _, locker := range w.lockers {
		for slot, held := range locker.store.Slots(0) {
			if held.Filled && held.Object == object {
				places = append(places, Place{Kind: PlaceLocker, Tile: locker.Tile, Slot: slot})
			}
		}
	}

	for _, rover := range w.RoverCollection.Entities() {
		roverComponent, ok := w.RoverComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		for slot, held := range roverComponent.Cargo.Slots(0) {
			if held.Filled && held.Object == object {
				places = append(places, Place{Kind: PlaceCargo, Holder: rover, Slot: slot})
			}
		}
	}

	for _, suit := range w.ObjectCollection.Entities() {
		if suitComponent, ok := w.ObjectComponentManager.GetComponent(suit); ok && suitComponent.Fitted && suitComponent.Canister == object {
			places = append(places, Place{Kind: PlaceSuit, Holder: suit})
		}
	}

	for i, store := range w.stores {
		for slot, held := range store.Slots(0) {
			if held.Filled && held.Object == object {
				places = append(places, Place{Kind: PlaceStore, Store: i, Slot: slot})
			}
		}
	}

	return places
}
