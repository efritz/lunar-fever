package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// SuitTuning is the air in a space suit, as a group of the world's Tuning.
type SuitTuning struct {
	// OxygenMs is how long the air of a full suit lasts with the helmet shut, in milliseconds.
	OxygenMs int64

	// RefillRate is how many times faster the air of a suit fills, with the helmet open in air
	// that can be breathed, than a shut helmet breathes it.
	RefillRate float32
}

// DefaultSuitTuning returns the air of a suit as it was tuned by hand: two minutes, and filled
// in a fifteenth of that.
func DefaultSuitTuning() SuitTuning {
	return SuitTuning{OxygenMs: 120000, RefillRate: 15}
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

// SuitOxygen returns how much of the air of the suit a scientist wears is left, from 0 to 1, and
// false if they wear none.
func SuitOxygen(ctx *World, scientist entity.Entity) (float32, bool) {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok {
		return 0, false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok || ctx.Tuning.Suit.OxygenMs <= 0 {
		return 0, false
	}

	left := 1 - float32(objectComponent.OxygenSpentMs)/float32(ctx.Tuning.Suit.OxygenMs)
	return max(0, min(1, left)), true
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

// breathSuit has a scientist breathe the air of their suit for a length of time: it is used up
// while the helmet is shut, and filled again, faster, while it is open in air that can be breathed.
func breathSuit(ctx *World, scientist entity.Entity, elapsedMs int64) {
	suit, ok := WearsSuit(ctx, scientist)
	if !ok {
		return
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(suit)
	if !ok {
		return
	}

	switch {
	case objectComponent.Sealed:
		objectComponent.OxygenSpentMs = min(objectComponent.OxygenSpentMs+elapsedMs, ctx.Tuning.Suit.OxygenMs)
	case objectComponent.OxygenSpentMs > 0 && breathableAt(ctx, scientist):
		objectComponent.OxygenSpentMs = max(0, objectComponent.OxygenSpentMs-int64(float32(elapsedMs)*ctx.Tuning.Suit.RefillRate))
	}
}
