package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// BoxKind is a sort of box that holds objects in places: a scientist's inventory, a receiving
// locker, and the cargo area of a rover are each one, and what is dragged from a place of one to a
// place of another or of the same (MoveItem) is what they have in common.
type BoxKind int

const (
	// BoxInventory is the inventory of the scientist who moves the item.
	BoxInventory BoxKind = iota

	// BoxLocker is the receiving locker on Tile.
	BoxLocker

	// BoxCargo is the cargo area of the rover that Rover is.
	BoxCargo
)

// ItemPlace is a place of a box: which box, and which of its places.
type ItemPlace struct {
	Box   BoxKind
	Tile  maps.Tile
	Rover entity.Entity
	Slot  int
}

// ItemAt returns the object in a place of a box, and false if the place is empty or is none of
// the box's.
func ItemAt(ctx *World, scientist entity.Entity, place ItemPlace) (entity.Entity, bool) {
	return ctx.itemAt(scientist, place)
}

// itemAt is ItemAt.
func (w *World) itemAt(scientist entity.Entity, place ItemPlace) (entity.Entity, bool) {
	switch place.Box {
	case BoxInventory:
		inventoryComponent, ok := w.InventoryComponentManager.GetComponent(scientist)
		if !ok || place.Slot < 0 || place.Slot >= len(inventoryComponent.Items) {
			return entity.Entity{}, false
		}

		item := inventoryComponent.Items[place.Slot]
		return item, item != (entity.Entity{})
	case BoxLocker:
		locker, ok := w.lockerOn(place.Tile)
		if !ok {
			return entity.Entity{}, false
		}

		return locker.store.At(place.Slot)
	case BoxCargo:
		roverComponent, ok := w.RoverComponentManager.GetComponent(place.Rover)
		if !ok {
			return entity.Entity{}, false
		}

		return roverComponent.Cargo.At(place.Slot)
	}

	return entity.Entity{}, false
}

// store returns the store of a box that is one, with how many places it has and whether an
// object of a kind may go in it, and false for the inventory, which is a list.
func (w *World) storeOf(place ItemPlace) (*SlotStore, int, bool) {
	switch place.Box {
	case BoxLocker:
		if locker, ok := w.lockerOn(place.Tile); ok {
			return locker.store, w.Tuning.Fixtures.LockerCapacity, true
		}
	case BoxCargo:
		if roverComponent, ok := w.RoverComponentManager.GetComponent(place.Rover); ok {
			return roverComponent.Cargo, w.Tuning.Rover.CargoSlots, true
		}
	}

	return nil, 0, false
}

// sameBox returns true if two places are of one box.
func sameBox(a, b ItemPlace) bool {
	return a.Box == b.Box && a.Tile == b.Tile && a.Rover == b.Rover
}

// CanMoveItem returns true if a scientist can move the object in one place of a box to another:
// they are up, the first place holds an object, and the second is free (and takes that object), or,
// in the same box, holds another that goes to the first in its stead. An inventory and a locker
// trade objects, and a cargo area trades only with itself, since a crate is too big to carry. How
// near the scientist is to the box is not asked: the client finds what is in reach.
func CanMoveItem(ctx *World, scientist entity.Entity, from, to ItemPlace) bool {
	if ctx.Fallen(scientist) || from == to {
		return false
	}

	object, ok := ctx.itemAt(scientist, from)
	if !ok {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok {
		return false
	}

	if !ctx.placeExists(to) {
		return false
	}

	if other, filled := ctx.itemAt(scientist, to); filled {
		// Two objects in one box change places
		if !sameBox(from, to) {
			return false
		}

		_ = other
		return true
	}

	switch to.Box {
	case BoxInventory:
		return objectComponent.Kind.Size() == SizeSmall && to.Slot < ctx.Tuning.Body.InventoryCapacity
	default:
		store, capacity, ok := ctx.storeOf(to)
		return ok && to.Slot >= 0 && to.Slot < capacity && store.Accepts(objectComponent.Kind) == nil
	}
}

// placeExists returns true if a place is one of a box that there is.
func (w *World) placeExists(place ItemPlace) bool {
	switch place.Box {
	case BoxInventory:
		return place.Slot >= 0 && place.Slot < w.Tuning.Body.InventoryCapacity
	default:
		_, capacity, ok := w.storeOf(place)
		return ok && place.Slot >= 0 && place.Slot < capacity
	}
}

// MoveItem moves the object in one place of a box to another place of a box, and returns true.
// The others are left where they are: it empties the first place, and fills the second, or in the
// same box swaps the two. It returns false, and does nothing, if the scientist cannot
// (CanMoveItem).
func MoveItem(ctx *World, scientist entity.Entity, from, to ItemPlace) bool {
	if !CanMoveItem(ctx, scientist, from, to) {
		return false
	}

	object, _ := ctx.itemAt(scientist, from)
	other, swap := ctx.itemAt(scientist, to)

	ctx.takeFrom(scientist, from)
	if swap {
		ctx.takeFrom(scientist, to)
		ctx.putAt(scientist, from, other)
	}
	ctx.putAt(scientist, to, object)

	// A suit that goes into a locker is taken off, and open, as when it is hung up
	if to.Box == BoxLocker {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object); ok {
			objectComponent.Worn, objectComponent.Sealed = false, false
		}
	}

	return true
}

// takeFrom empties a place of a box, which holds an object.
func (w *World) takeFrom(scientist entity.Entity, place ItemPlace) {
	if place.Box == BoxInventory {
		if inventoryComponent, ok := w.InventoryComponentManager.GetComponent(scientist); ok && place.Slot < len(inventoryComponent.Items) {
			inventoryComponent.remove(inventoryComponent.Items[place.Slot])
		}

		return
	}

	if store, _, ok := w.storeOf(place); ok {
		store.Take(place.Slot)
	}
}

// putAt fills a place of a box, which is empty, with an object.
func (w *World) putAt(scientist entity.Entity, place ItemPlace, object entity.Entity) {
	if place.Box == BoxInventory {
		if inventoryComponent, ok := w.InventoryComponentManager.GetComponent(scientist); ok {
			for len(inventoryComponent.Items) <= place.Slot {
				inventoryComponent.Items = append(inventoryComponent.Items, entity.Entity{})
			}
			inventoryComponent.Items[place.Slot] = object
		}

		return
	}

	if store, _, ok := w.storeOf(place); ok {
		store.Put(place.Slot, object)
	}
}
