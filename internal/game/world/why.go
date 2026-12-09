package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Why returns, in a few words, why an action that a thing offers a scientist is grey, for the
// menu to say where the reason is clear: an inventory that is full, a door that is open, a
// rover that moves. It is empty for an action that can be done, and for one whose reason is not
// worth saying or is not known. It reads what the choices read, and is asked of one action at a
// time, for the one the player points at.
func Why(ctx *World, scientist entity.Entity, target Interactable, action Action) string {
	if ctx.Fallen(scientist) {
		return "You are down"
	}

	switch target.Kind {
	case InteractableDoorway:
		return whyDoorway(ctx, scientist, target, action)
	case InteractableSwitch:
		return whyDoor(ctx, switchOn(ctx, target.Tile).Door, action)
	case InteractableRover:
		return whyRover(ctx, scientist, target, action)
	case InteractableObject:
		return whyObject(ctx, scientist, target, action)
	case InteractableFallen:
		if action == ActionLoot {
			return "No room to carry it"
		}
	case InteractableBreach:
		if action == ActionSealBreach {
			return "Someone is in the hole"
		}
	case InteractableInfected:
		if action == ActionTakeControl {
			if _, driving := Driving(ctx, scientist); driving {
				return "Get out of the rover first"
			}
		}
	case InteractableScientist:
		if action == ActionInfect {
			return whyInfect(ctx, scientist, target.Entity)
		}
	case InteractableCarried:
		return whyCarried(ctx, scientist, target, action)
	}

	return ""
}

// whyDoorway says why an action of a doorway is grey.
func whyDoorway(ctx *World, scientist entity.Entity, target Interactable, action Action) string {
	switch action {
	case ActionOpenDoor, ActionCloseDoor:
		return whyDoor(ctx, target.Edge, action)
	case ActionPressurizeDoor, ActionDepressurizeDoor:
		return whyCycle(ctx, target.Edge)
	case ActionOverrideDoor:
		switch component, _ := ctx.doorOn(target.Edge); {
		case !HasKeycard(ctx, scientist):
			return "Needs a keycard"
		case component != nil && component.Locked:
			return "The door is locked"
		case ctx.doorOpen(target.Edge):
			return "The door is open"
		}
	}

	return ""
}

// whyCycle says why a chamber cannot be brought to the pressure of the door's side: the door is
// locked, a door is open or has been asked to open, the air is still changing, or it is being
// cycled already.
func whyCycle(ctx *World, edge maps.EdgeRef) string {
	lock, _, ok := ctx.AirLockOf(edge)
	if !ok {
		return "Not an air lock"
	}

	if component, ok := ctx.doorOn(edge); !ok || component.Locked {
		return "The door is locked"
	}

	if ctx.Air.Cycling(lock.Room) {
		return "Already cycling"
	}

	for doorway, doors := range lock.Doorways {
		for _, door := range doors {
			if _, ok := ctx.doorOn(door); !ok {
				return "A door of the air lock is gone"
			}

			if ctx.doorOpen(door) || ctx.doorAsked(door) {
				if _, here, _ := ctx.AirLockOf(edge); here == doorway {
					return "This door is open"
				}

				return "The other door is open"
			}
		}
	}

	return "The air is still changing"
}

// whyDoor says why a door cannot be asked to open or to shut.
func whyDoor(ctx *World, edge maps.EdgeRef, action Action) string {
	component, ok := ctx.doorOn(edge)
	if !ok || !component.Operated && action != ActionOpenDoor && action != ActionCloseDoor {
		return ""
	}

	switch {
	case action == ActionOpenDoor && component.Locked:
		return "The door is locked"
	case action == ActionOpenDoor && component.Held:
		return "The door is open"
	case action == ActionCloseDoor && !component.Held:
		return "The door is shut"
	case action == ActionCloseDoor:
		return "Someone is in the doorway"
	}

	if _, _, airLock := ctx.AirLockOf(edge); airLock {
		if lock, doorway, _ := ctx.AirLockOf(edge); lock != nil {
			for _, other := range lock.Doorways[1-doorway] {
				if _, ok := ctx.doorOn(other); !ok {
					return "A door of the air lock is gone"
				}
				if ctx.doorOpen(other) || ctx.doorAsked(other) {
					return "The other door is open"
				}
			}
		}

		return "The air does not match yet"
	}

	return ""
}

// whyRover says why an action of a rover is grey.
func whyRover(ctx *World, scientist entity.Entity, target Interactable, action Action) string {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(target.Entity)
	if !ok {
		return ""
	}

	physicsComponent, bodied := ctx.PhysicsComponentManager.GetComponent(target.Entity)
	moving := bodied && physicsComponent.Body.LinearVelocity.Len() >= StandingSpeed

	switch action {
	case ActionEnterRover:
		if roverComponent.Driven {
			return "Someone is driving it"
		}
	case ActionExitRover:
		if moving {
			return "It is still moving"
		}

		return "No room beside it"
	case ActionLoad:
		switch {
		case moving:
			return "It is still moving"
		case roverComponent.Cargo.Count() >= ctx.Tuning.Rover.CargoSlots:
			return "The cargo is full"
		default:
			return "No crate beside it"
		}
	case ActionUnload:
		switch {
		case roverComponent.Cargo.Count() == 0:
			return "Nothing in the cargo"
		case moving:
			return "It is still moving"
		default:
			return "No room beside it"
		}
	case ActionOpenDoor, ActionCloseDoor:
		if _, ok := switchInReachOfRover(ctx, target.Entity); !ok {
			return "No switch in reach"
		}
	}

	return ""
}

// whyObject says why an action of an object that lies on the floor is grey.
func whyObject(ctx *World, scientist entity.Entity, target Interactable, action Action) string {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
	if !ok {
		return ""
	}

	switch action {
	case ActionPickUp:
		inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
		switch {
		case objectComponent.Armed:
			return "It is armed"
		case ok && ctx.InventoryFull(inventoryComponent):
			return "Inventory full"
		}
	case ActionArm:
		if objectComponent.Armed {
			return "Armed already"
		}
	case ActionLoad:
		for _, rover := range ctx.RoverCollection.Entities() {
			if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover); ok && physicsComponent.Body.LinearVelocity.Len() >= StandingSpeed {
				return "The rover is moving"
			}
		}

		for _, rover := range ctx.RoverCollection.Entities() {
			if roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover); ok && roverComponent.Cargo != nil {
				if _, free := roverComponent.Cargo.FirstFree(ctx.Tuning.Rover.CargoSlots); !free {
					return "The cargo is full"
				}
			}
		}

		return "No rover beside it"
	}

	return ""
}

// whyCarried says why an action of an object that is carried is grey.
func whyCarried(ctx *World, scientist entity.Entity, target Interactable, action Action) string {
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
	if !ok {
		return ""
	}

	switch action {
	case ActionPutDown:
		if objectComponent.Worn {
			return "Take it off first"
		}

		return "No room to put it down"
	case ActionSealHelmet:
		return "There is no air to seal on"
	case ActionRemoveCanister:
		if objectComponent.Sealed {
			return "Open the helmet first"
		}

		return "No room to carry it"
	case ActionInstallCanister:
		if objectComponent.Sealed {
			return "Open the helmet first"
		}

		return "No canister carried"
	}

	return ""
}

// whyInfect says why the infection of a scientist cannot be begun, which is the first of what
// CanStartInfection asks that is not so.
func whyInfect(ctx *World, scientist, target entity.Entity) string {
	controlled, _ := ctx.Controlled()
	switch {
	case scientist != controlled:
		return "Only the body you hold infects"
	case !ctx.Infected(scientist):
		return "You are not infected"
	case Sealed(ctx, scientist):
		return "Your helmet is shut"
	case Sealed(ctx, target):
		return "Their helmet is shut"
	}

	if _, driving := Driving(ctx, scientist); driving {
		return "Get out of the rover first"
	}

	if _, driving := Driving(ctx, target); driving {
		return "They are in the rover"
	}

	if !ctx.infectable(scientist, target) {
		return "Too far, or something is in the way"
	}

	return ""
}
