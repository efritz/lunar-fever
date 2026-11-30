package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// InteractionReach is how far a scientist can be from something and still work at it.
const InteractionReach = float32(72)

// Interactable is something of the base that a scientist can work at. Today that is a
// doorway.
type Interactable struct {
	// Position is the middle of it.
	Position math.Vector

	// Door is the first of the doors of the doorway.
	Door maps.EdgeRef
}

// Action is something a scientist can do to an Interactable.
type Action int

const (
	ActionLockDoor Action = iota
	ActionUnlockDoor
)

// Label returns the word for an action that a player is shown.
func (a Action) Label() string {
	switch a {
	case ActionLockDoor:
		return "Lock"
	case ActionUnlockDoor:
		return "Unlock"
	default:
		return ""
	}
}

// Choice is an action that something offers, and whether it can be done as things stand.
// What a thing offers does not change with its state, so that each action is always found
// in the same place among the others.
type Choice struct {
	Action  Action
	Enabled bool
}

// InteractableFor returns what a scientist could start working at now: the nearest thing in
// its reach, if it is free to interact at all (CanInteract).
func InteractableFor(ctx *World, scientist entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	interactionComponent, ok := ctx.InteractionComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	healthComponent, ok := ctx.HealthComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	if !CanInteract(physicsComponent, interactionComponent, healthComponent) {
		return Interactable{}, false
	}

	return InteractableInReach(ctx, physicsComponent.Body.Position)
}

// InteractableInReach returns the nearest thing that can be worked at from a point of the
// world. The flag is false if nothing is in reach.
func InteractableInReach(ctx *World, from math.Vector) (Interactable, bool) {
	var nearest maps.EdgeRef
	nearestDistance, found := InteractionReach, false

	// The first of two doors equally near, in the order they were made
	for _, entity := range ctx.DoorCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		doorComponent, ok := ctx.DoorComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < nearestDistance {
			nearest, nearestDistance, found = doorComponent.Edge, distance, true
		}
	}

	if !found {
		return Interactable{}, false
	}

	first, _, ok := ctx.doorway(nearest)
	if !ok {
		return Interactable{}, false
	}

	center, _ := ctx.DoorwayCenter(first)
	return Interactable{Position: center, Door: first}, true
}

// Choices returns the actions that something offers.
func Choices(ctx *World, target Interactable) []Choice {
	locked := ctx.DoorLocked(target.Door)

	return []Choice{
		{Action: ActionLockDoor, Enabled: !locked},
		{Action: ActionUnlockDoor, Enabled: locked},
	}
}

// Interact does an action to something. It returns false, and does nothing, if the action
// cannot be done to it as things stand.
func Interact(ctx *World, target Interactable, action Action) bool {
	for _, choice := range Choices(ctx, target) {
		if choice.Action != action || !choice.Enabled {
			continue
		}

		switch action {
		case ActionLockDoor:
			return SetDoorLocked(ctx, target.Door, true)
		case ActionUnlockDoor:
			return SetDoorLocked(ctx, target.Door, false)
		}
	}

	return false
}
