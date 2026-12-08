package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// SuitTuning is the air in a space suit, as a group of the world's Tuning.
type SuitTuning struct {
	// OxygenMs is how long the air of a full canister lasts with the helmet of the suit it is
	// fitted to shut, in milliseconds.
	OxygenMs int64
}

// DefaultSuitTuning returns the air of a canister as it was tuned by hand: two minutes.
func DefaultSuitTuning() SuitTuning {
	return SuitTuning{OxygenMs: 120000}
}

// fitCanister fits a new, full canister to an object if it is a suit, and does nothing for any
// other. A canister is an object that is carried and has no body, and is held by the suit.
func fitCanister(ctx *World, object entity.Entity) {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok || objectComponent.Kind != ObjectSuit {
		return
	}

	canister := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(canister, constants.KindObject)
	ctx.ObjectComponentManager.AddComponent(canister, &ObjectComponent{Kind: ObjectCanister, Carried: true})

	objectComponent.Canister, objectComponent.Fitted = canister, true
}

// SuitChangedEvent says that a scientist put a suit on, sealed it, opened its helmet, or took it
// off. Worn and Sealed are the state after.
type SuitChangedEvent struct {
	Scientist entity.Entity
	Suit      entity.Entity
	Worn      bool
	Sealed    bool
}

// WearsSuit returns the suit that a scientist has on, and false if they have none on.
func WearsSuit(ctx *World, scientist entity.Entity) (entity.Entity, bool) {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return entity.Entity{}, false
	}

	for _, item := range inventoryComponent.Items {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(item); ok && objectComponent.Kind == ObjectSuit && objectComponent.Worn {
			return item, true
		}
	}

	return entity.Entity{}, false
}

// Sealed returns true if a scientist wears a suit whose helmet is shut: they breathe the air that
// is in it, and are not touched by the air outside.
func Sealed(ctx *World, scientist entity.Entity) bool {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	return ok && objectComponent.Sealed
}

// carriedSuit returns the component of a suit that a scientist carries, if the object is one.
func carriedSuit(ctx *World, scientist, suit entity.Entity) (*ObjectComponent, bool) {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return nil, false
	}

	for _, item := range inventoryComponent.Items {
		if item != suit {
			continue
		}

		objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
		return objectComponent, ok && objectComponent.Kind == ObjectSuit
	}

	return nil, false
}

// CanPutOn returns true if a scientist can put a suit on: they are up and carry it, it is not
// worn, and they wear no other. It goes on with the helmet open.
func CanPutOn(ctx *World, scientist, suit entity.Entity) bool {
	objectComponent, ok := carriedSuit(ctx, scientist, suit)
	if !ok || objectComponent.Worn || ctx.Fallen(scientist) {
		return false
	}

	_, wearing := WearsSuit(ctx, scientist)
	return !wearing
}

// PutOn has a scientist put a suit they carry on, with the helmet open. It returns false, and
// does nothing, if they cannot (CanPutOn).
func PutOn(ctx *World, scientist, suit entity.Entity) bool {
	if !CanPutOn(ctx, scientist, suit) {
		return false
	}

	objectComponent, ok := carriedSuit(ctx, scientist, suit)
	if !ok {
		return false
	}

	objectComponent.Worn = true
	announceSuit(ctx, scientist, suit, objectComponent)

	return true
}

// breathableAt returns true if the room under a scientist has air that can be breathed: a
// helmet shut there has air in it.
func breathableAt(ctx *World, scientist entity.Entity) bool {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	return ctx.RoomState(ctx.Rooms.AtPoint(physicsComponent.Body.Position)).Pressure >= BreathablePressure
}

// CanSealHelmet returns true if a scientist can shut the helmet of the suit they wear: they are up,
// the helmet is open, and the room under them has air to take into it (BreathablePressure), since
// a suit has air in it only if it was shut on some.
func CanSealHelmet(ctx *World, scientist entity.Entity) bool {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok || ctx.Fallen(scientist) {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	return ok && !objectComponent.Sealed && breathableAt(ctx, scientist)
}

// SealHelmet has a scientist shut the helmet of the suit they wear. It returns false, and does
// nothing, if they cannot (CanSealHelmet).
func SealHelmet(ctx *World, scientist entity.Entity) bool {
	if !CanSealHelmet(ctx, scientist) {
		return false
	}

	suit, _ := WearsSuit(ctx, scientist)
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok {
		return false
	}

	objectComponent.Sealed = true
	announceSuit(ctx, scientist, suit, objectComponent)

	return true
}

// OpenHelmet has a scientist open the helmet of the suit they wear, in vacuum too. It returns
// false, and does nothing, if the helmet is open already or they wear none.
func OpenHelmet(ctx *World, scientist entity.Entity) bool {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok || ctx.Fallen(scientist) {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || !objectComponent.Sealed {
		return false
	}

	objectComponent.Sealed = false
	announceSuit(ctx, scientist, suit, objectComponent)

	return true
}

// TakeOff has a scientist take off the suit they wear, with the helmet open or shut, in vacuum
// too. It stays in their inventory. It returns false, and does nothing, if they wear none.
func TakeOff(ctx *World, scientist entity.Entity) bool {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok || ctx.Fallen(scientist) {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok {
		return false
	}

	objectComponent.Worn, objectComponent.Sealed = false, false
	announceSuit(ctx, scientist, suit, objectComponent)

	return true
}

func announceSuit(ctx *World, scientist, suit entity.Entity, objectComponent *ObjectComponent) {
	ctx.SuitChanged.Publish(SuitChangedEvent{Scientist: scientist, Suit: suit, Worn: objectComponent.Worn, Sealed: objectComponent.Sealed})
}

// SuitOxygen returns how much of the air of the canister in the suit a scientist wears is left,
// from 0 to 1, and false if they wear no suit. A suit with no canister has none.
func SuitOxygen(ctx *World, scientist entity.Entity) (float32, bool) {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok {
		return 0, false
	}

	return suitAir(ctx, suit), true
}

// suitAir returns how much air the canister fitted to a suit has left, from 0 to 1.
func suitAir(ctx *World, suit entity.Entity) float32 {
	suitComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || !suitComponent.Fitted || ctx.Tuning.Suit.OxygenMs <= 0 {
		return 0
	}

	return canisterAir(ctx, suitComponent.Canister)
}

// canisterAir returns how much air a canister has left, from 0 to 1.
func canisterAir(ctx *World, canister entity.Entity) float32 {
	canisterComponent, ok := ctx.ObjectComponentManager.GetComponent(canister)
	if !ok || ctx.Tuning.Suit.OxygenMs <= 0 {
		return 0
	}

	left := 1 - float32(canisterComponent.OxygenSpentMs)/float32(ctx.Tuning.Suit.OxygenMs)
	return max(0, min(1, left))
}

// AirAround returns the pressure of the room the middle of a scientist's body is in, from none
// (0) to full (1).
func AirAround(ctx *World, scientist entity.Entity) float32 {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return 0
	}

	return ctx.RoomState(ctx.Rooms.AtPoint(physicsComponent.Body.Position)).Pressure
}

// breathSuit has a scientist breathe the air of the canister of their suit for a length of time,
// which is used up while the helmet is shut, and not otherwise: with it open they breathe the
// room.
func breathSuit(ctx *World, scientist entity.Entity, elapsedMs int64) {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok {
		return
	}

	suitComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || !suitComponent.Sealed || !suitComponent.Fitted {
		return
	}

	if canisterComponent, ok := ctx.ObjectComponentManager.GetComponent(suitComponent.Canister); ok {
		canisterComponent.OxygenSpentMs = min(canisterComponent.OxygenSpentMs+elapsedMs, ctx.Tuning.Suit.OxygenMs)
	}
}

// CanInstallCanister returns true if a scientist can fit a canister that they carry to a suit
// that they carry: the suit has none fitted and is not shut, since the canister is changed with
// the helmet open.
func CanInstallCanister(ctx *World, scientist, suit, canister entity.Entity) bool {
	suitComponent, ok := carriedSuit(ctx, scientist, suit)
	if !ok || suitComponent.Fitted || suitComponent.Sealed || ctx.Fallen(scientist) {
		return false
	}

	_, _, carried := ctx.carries(scientist, canister)
	canisterComponent, ok := ctx.ObjectComponentManager.GetComponent(canister)

	return carried && ok && canisterComponent.Kind == ObjectCanister
}

// BestCanister returns the canister a scientist carries that has the most air, the first of two
// that have as much, which is the one that a suit is fitted with.
func BestCanister(ctx *World, scientist entity.Entity) (entity.Entity, bool) {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return entity.Entity{}, false
	}

	var (
		best  entity.Entity
		most  float32
		found bool
	)

	for _, item := range inventoryComponent.Items {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(item); ok && objectComponent.Kind == ObjectCanister {
			if air := canisterAir(ctx, item); !found || air > most {
				best, most, found = item, air, true
			}
		}
	}

	return best, found
}

// InstallCanister fits the canister with the most air that a scientist carries to a suit that they carry. The
// canister leaves their inventory. It returns false, and does nothing, if they cannot
// (CanInstallCanister).
func InstallCanister(ctx *World, scientist, suit entity.Entity) bool {
	canister, ok := BestCanister(ctx, scientist)
	if !ok || !CanInstallCanister(ctx, scientist, suit, canister) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	suitComponent, suitOK := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || !suitOK {
		return false
	}

	inventoryComponent.Items = slices.DeleteFunc(inventoryComponent.Items, func(item entity.Entity) bool { return item == canister })
	suitComponent.Canister, suitComponent.Fitted = canister, true

	return true
}

// CanRemoveCanister returns true if a scientist can take the canister out of a suit that they
// carry: it has one fitted and is not shut, and they have room to carry the canister.
func CanRemoveCanister(ctx *World, scientist, suit entity.Entity) bool {
	suitComponent, ok := carriedSuit(ctx, scientist, suit)
	if !ok || !suitComponent.Fitted || suitComponent.Sealed || ctx.Fallen(scientist) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	return ok && !ctx.InventoryFull(inventoryComponent)
}

// RemoveCanister takes the canister out of a suit that a scientist carries, into their
// inventory. It returns false, and does nothing, if they cannot (CanRemoveCanister).
func RemoveCanister(ctx *World, scientist, suit entity.Entity) bool {
	if !CanRemoveCanister(ctx, scientist, suit) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	suitComponent, suitOK := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || !suitOK {
		return false
	}

	inventoryComponent.Items = append(inventoryComponent.Items, suitComponent.Canister)
	suitComponent.Canister, suitComponent.Fitted = entity.Entity{}, false

	return true
}
