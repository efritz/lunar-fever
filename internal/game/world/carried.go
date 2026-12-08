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

// carriedChoices is what an object that is carried offers. A suit offers the two ends of each of
// its states, of which one is enabled at a time (Put on or Take off, and when it is on, Seal
// helmet or Open helmet), and they are side by side in the order of the actions, so each pair is
// one place of the menu. Every object offers Put down, which a suit that is worn refuses until it
// is taken off, as anything that has an active state that locks it in the inventory does.
func carriedChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
	if !ok {
		return choices
	}

	if objectComponent.Kind == ObjectSuit {
		up := !ctx.Fallen(scientist)
		choices = append(choices,
			Choice{Action: ActionPutOn, Enabled: !objectComponent.Worn && CanPutOn(ctx, scientist, target.Entity)},
			Choice{Action: ActionTakeOff, Enabled: objectComponent.Worn && up},
			Choice{Action: ActionSealHelmet, Enabled: objectComponent.Worn && !objectComponent.Sealed && CanSealHelmet(ctx, scientist)},
			Choice{Action: ActionOpenHelmet, Enabled: objectComponent.Worn && objectComponent.Sealed && up},
			Choice{Action: ActionInstallCanister, Enabled: installable(ctx, scientist, target.Entity)},
			Choice{Action: ActionRemoveCanister, Enabled: CanRemoveCanister(ctx, scientist, target.Entity)},
		)
	}

	return append(choices, Choice{Action: ActionPutDown, Enabled: !objectComponent.Worn && objectComponent.Kind.Size() == SizeSmall && canDropObject(ctx, scientist, target.Entity)})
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
	case ActionInstallCanister:
		return InstallCanister(ctx, scientist, target.Entity)
	case ActionRemoveCanister:
		return RemoveCanister(ctx, scientist, target.Entity)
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

// installable returns true if a scientist carries a canister that they could fit to a suit.
func installable(ctx *World, scientist, suit entity.Entity) bool {
	canister, ok := BestCanister(ctx, scientist)
	return ok && CanInstallCanister(ctx, scientist, suit, canister)
}
