package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// CarriedInteractable returns an object that a scientist carries as something to work at from
// their inventory, found where the scientist is now. The flag is false if they do not carry it
// or are not up.
func CarriedInteractable(ctx *World, scientist, object entity.Entity) (Interactable, bool) {
	if _, _, carried := ctx.carries(scientist, object); !carried {
		return Interactable{}, false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableCarried, Position: physicsComponent.Body.Position, Entity: object}, true
}

// findNothing is the find of a kind that is never in reach.
func findNothing(*World, math.Vector, float32) (Interactable, float32, bool) {
	return Interactable{}, 0, false
}

// carriedChoices is the ring of an object that is carried, which is three places whatever the
// object: the one use it has (a suit's follows its state: Put on, Seal helmet, then Open helmet),
// Take off, which only a suit that is worn has, and Put down.
func carriedChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	use := Choice{Action: ActionUse}
	takeOff := Choice{Action: ActionTakeOff}
	putDown := Choice{Action: ActionPutDown}

	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity); ok {
		if objectComponent.Kind == ObjectSuit {
			switch {
			case !objectComponent.Worn:
				use = Choice{Action: ActionPutOn, Enabled: CanPutOn(ctx, scientist, target.Entity)}
			case !objectComponent.Sealed:
				use = Choice{Action: ActionSealHelmet, Enabled: CanSealHelmet(ctx, scientist)}
			default:
				use = Choice{Action: ActionOpenHelmet, Enabled: !ctx.Fallen(scientist)}
			}

			takeOff.Enabled = objectComponent.Worn && !ctx.Fallen(scientist)
		}

		putDown.Enabled = !objectComponent.Worn && objectComponent.Kind.Size() == SizeSmall && canDropObject(ctx, scientist, target.Entity)
	}

	return append(choices, use, takeOff, putDown)
}

// actAtCarried does an action of the ring of an object that is carried.
func actAtCarried(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionPutOn:
		return PutOn(ctx, scientist, target.Entity)
	case ActionSealHelmet:
		return SealHelmet(ctx, scientist)
	case ActionOpenHelmet:
		return OpenHelmet(ctx, scientist)
	case ActionTakeOff:
		return TakeOff(ctx, scientist)
	case ActionPutDown:
		return DropObject(ctx, scientist, target.Entity)
	}

	return false
}

// canDropObject returns true if a scientist carries an object that is not worn, and has a
// place to set it down (DropSpot).
func canDropObject(ctx *World, scientist, object entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok || !slices.Contains(inventoryComponent.Items, object) {
		return false
	}

	_, ok = DropSpot(ctx, scientist)
	return ok
}
