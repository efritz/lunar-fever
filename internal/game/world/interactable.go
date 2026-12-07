package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// InteractionReach is how far a scientist can be from something and still work at it.
const InteractionReach = float32(72)

// InteractableKind is what sort of thing an Interactable is.
type InteractableKind int

const (
	InteractableDoorway InteractableKind = iota
	InteractableRover
	InteractableBreach
	InteractableObject
	InteractableFallen
	InteractableInfected
	InteractableSwitch
)

// Interactable is something of the base that a scientist can work at: a doorway, the
// rover, the hole a breach has left, an object lying on the floor, a fallen scientist
// with something on them, or an infected scientist that the player could take control of.
type Interactable struct {
	Kind InteractableKind

	// Position is the middle of it, where it was when it was found. The rover moves.
	Position math.Vector

	// Door is the first of the doors of a doorway.
	Door maps.EdgeRef

	// Rover is the rover.
	Rover entity.Entity

	// Breach is the edge of the map that the hole of a breach is on.
	Breach maps.EdgeRef

	// Object is the object.
	Object entity.Entity

	// Fallen is the fallen scientist.
	Fallen entity.Entity

	// Infected is the infected scientist.
	Infected entity.Entity

	// Switch is the switch of a doorway.
	Switch maps.Tile
}

// Same returns true if two interactables are the same thing, wherever each was found.
func (i Interactable) Same(other Interactable) bool {
	return i.Kind == other.Kind && i.Door == other.Door && i.Rover == other.Rover && i.Breach == other.Breach && i.Object == other.Object && i.Fallen == other.Fallen && i.Infected == other.Infected && i.Switch == other.Switch
}

// Action is something a scientist can do to an Interactable.
type Action int

const (
	ActionLockDoor Action = iota
	ActionUnlockDoor
	ActionEnterRover
	ActionExitRover
	ActionSealBreach
	ActionPickUp
	ActionLoot
	ActionArm
	ActionTakeControl
	ActionOpenDoor
	ActionCloseDoor
)

// Label returns the word for an action that a player is shown.
func (a Action) Label() string {
	switch a {
	case ActionLockDoor:
		return "Lock"
	case ActionUnlockDoor:
		return "Unlock"
	case ActionEnterRover:
		return "Enter"
	case ActionExitRover:
		return "Exit"
	case ActionSealBreach:
		return "Seal"
	case ActionPickUp:
		return "Take"
	case ActionLoot:
		return "Loot"
	case ActionArm:
		return "Arm"
	case ActionTakeControl:
		return "Take control"
	case ActionOpenDoor:
		return "Open"
	case ActionCloseDoor:
		return "Close"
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

// InteractableFor returns what a scientist could start working at now: what is in its
// reach (InteractableInReachOf), if it is free to interact at all (CanInteract). A driver
// is carried at rest in the rover, and so is free to however fast the rover rolls.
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

	return InteractableInReachOf(ctx, scientist)
}

// InteractableInReachOf returns what is in the reach of a scientist, whether or not it is
// free to interact: the rover, for a scientist who is driving it, and otherwise the nearest
// thing to where it stands.
func InteractableInReachOf(ctx *World, scientist entity.Entity) (Interactable, bool) {
	if rover, ok := Driving(ctx, scientist); ok {
		return roverInteractable(ctx, rover)
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	return InteractableInReach(ctx, physicsComponent.Body.Position)
}

// roverInteractable returns a rover as something to work at.
func roverInteractable(ctx *World, rover entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableRover, Position: physicsComponent.Body.Position, Rover: rover}, true
}

// objectInteractable returns an object that lies on the floor as something to work at.
func objectInteractable(ctx *World, object entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableObject, Position: physicsComponent.Body.Position, Object: object}, true
}

// fallenInteractable returns a fallen scientist as something to work at.
func fallenInteractable(ctx *World, fallen entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(fallen)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableFallen, Position: physicsComponent.Body.Position, Fallen: fallen}, true
}

// infectedInteractable returns an infected scientist as something to work at.
func infectedInteractable(ctx *World, infected entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(infected)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableInfected, Position: physicsComponent.Body.Position, Infected: infected}, true
}

// InteractableInReach returns the nearest thing that can be worked at from a point of the
// world. The flag is false if nothing is in reach. Of two things as near as each other it
// is a door, then a breach, then an object, then a fallen scientist, then a rover. An infected
// scientist is the last of them, so that it is taken only where it is nearer than the rest.
func InteractableInReach(ctx *World, from math.Vector) (Interactable, bool) {
	var nearest maps.EdgeRef
	nearestDistance, found := InteractionReach, false

	var nearestRover entity.Entity
	foundRover := false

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

	// A switch is measured to the middle of its tile, and is found where it is nearer than
	// every door
	var nearestSwitch Switch
	foundSwitch := false

	for _, candidate := range ctx.switches {
		if distance := candidate.Position.Sub(from).Len(); distance < nearestDistance {
			nearestSwitch, nearestDistance, foundSwitch = candidate, distance, true
		}
	}

	// The reach is measured to the nearest part of the hole of a breach
	var nearestBreach BreachedEdge
	foundBreach := false

	for _, breach := range ctx.breaches {
		a, b := breach.Ends()
		if distance := math.PointToSegmentDistance(from, a, b); distance < nearestDistance {
			nearestBreach, nearestDistance, foundBreach = breach, distance, true
		}
	}

	// The first of two objects equally near, in the order they were made. One that is
	// carried has no body, and is not there to be found.
	var nearestObject entity.Entity
	foundObject := false

	for _, object := range ctx.ObjectCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < nearestDistance {
			nearestObject, nearestDistance, foundObject = object, distance, true
		}
	}

	// A fallen scientist is something to work at for as long as they have something on
	// them. The first of two equally near, in the order they were made.
	var nearestFallen entity.Entity
	foundFallen := false

	for _, scientist := range ctx.ScientistCollection.Entities() {
		if !ctx.Fallen(scientist) {
			continue
		}

		inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
		if !ok || len(inventoryComponent.Items) == 0 {
			continue
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < nearestDistance {
			nearestFallen, nearestDistance, foundFallen = scientist, distance, true
		}
	}

	// The reach is measured to the collider of a rover, as it is to a door
	for _, rover := range ctx.RoverCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < nearestDistance {
			nearestRover, nearestDistance, foundRover = rover, distance, true
		}
	}

	// An infected scientist that is alive and is not the player's own body. The first of two
	// equally near, in the order they were made.
	var nearestInfected entity.Entity
	foundInfected := false

	controlled, _ := ctx.Controlled()
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if scientist == controlled || ctx.Fallen(scientist) || !ctx.Infected(scientist) {
			continue
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < nearestDistance {
			nearestInfected, nearestDistance, foundInfected = scientist, distance, true
		}
	}

	// Whatever was found last was nearer than everything found before it
	if foundInfected {
		return infectedInteractable(ctx, nearestInfected)
	}

	if foundRover {
		return roverInteractable(ctx, nearestRover)
	}

	if foundFallen {
		return fallenInteractable(ctx, nearestFallen)
	}

	if foundObject {
		return objectInteractable(ctx, nearestObject)
	}

	if foundBreach {
		return Interactable{Kind: InteractableBreach, Position: nearestBreach.Center(), Breach: nearestBreach.EdgeRef}, true
	}

	if foundSwitch {
		return Interactable{Kind: InteractableSwitch, Position: nearestSwitch.Position, Door: nearestSwitch.Door, Switch: nearestSwitch.Tile}, true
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

// Choices returns the actions that something offers a scientist. Which it offers is the
// same for everyone. Whether one can be done may depend on who asks: an object can be
// taken only by a scientist with room to carry it.
func Choices(ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return AppendChoices(nil, ctx, scientist, target)
}

// AppendChoices is Choices, written to the end of a list that the caller keeps and reuses
// where it asks on every update or frame, so that asking allocates nothing.
func AppendChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	if target.Kind == InteractableFallen {
		return append(choices, Choice{Action: ActionLoot, Enabled: CanLoot(ctx, scientist, target.Fallen)})
	}

	if target.Kind == InteractableInfected {
		return append(choices, Choice{Action: ActionTakeControl, Enabled: CanPossess(ctx, scientist, target.Infected)})
	}

	if target.Kind == InteractableObject {
		return append(choices,
			Choice{Action: ActionPickUp, Enabled: CanPickUp(ctx, scientist, target.Object)},
			Choice{Action: ActionArm, Enabled: CanArm(ctx, target.Object)},
		)
	}

	if target.Kind == InteractableRover {
		roverComponent, ok := ctx.RoverComponentManager.GetComponent(target.Rover)
		_, canExit := exitSpot(ctx, target.Rover)

		// The driver works the switch of a doorway from the seat, and what it offers does not
		// change with whether there is one in reach
		canOpen, canClose := roverSwitchChoices(ctx, target.Rover)

		return append(choices,
			Choice{Action: ActionEnterRover, Enabled: ok && !roverComponent.Driven},
			Choice{Action: ActionExitRover, Enabled: canExit},
			Choice{Action: ActionOpenDoor, Enabled: canOpen},
			Choice{Action: ActionCloseDoor, Enabled: canClose},
		)
	}

	if target.Kind == InteractableSwitch {
		return append(choices,
			Choice{Action: ActionOpenDoor, Enabled: canHoldDoor(ctx, target.Door, true)},
			Choice{Action: ActionCloseDoor, Enabled: canHoldDoor(ctx, target.Door, false)},
		)
	}

	if target.Kind == InteractableBreach {
		return append(choices, Choice{Action: ActionSealBreach, Enabled: CanSeal(ctx, target.Breach)})
	}

	locked := ctx.DoorLocked(target.Door)

	return append(choices,
		Choice{Action: ActionLockDoor, Enabled: !locked},
		Choice{Action: ActionUnlockDoor, Enabled: locked},
	)
}

// Interact has a scientist do an action to something. It returns false, and does nothing,
// if the action cannot be done to it as things stand.
func Interact(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	for _, choice := range Choices(ctx, scientist, target) {
		if choice.Action != action || !choice.Enabled {
			continue
		}

		switch action {
		case ActionLockDoor:
			return SetDoorLocked(ctx, target.Door, true)
		case ActionUnlockDoor:
			return SetDoorLocked(ctx, target.Door, false)
		case ActionOpenDoor, ActionCloseDoor:
			door := target.Door
			if target.Kind == InteractableRover {
				found, ok := switchInReachOfRover(ctx, target.Rover)
				if !ok {
					return false
				}
				door = found.Door
			}
			return SetDoorHeld(ctx, door, action == ActionOpenDoor)
		case ActionEnterRover:
			return EnterRover(ctx, scientist, target.Rover)
		case ActionExitRover:
			if rover, ok := Driving(ctx, scientist); !ok || rover != target.Rover {
				return false
			}
			return ExitRover(ctx, target.Rover)
		case ActionSealBreach:
			return Seal(ctx, target.Breach)
		case ActionPickUp:
			return PickUp(ctx, scientist, target.Object)
		case ActionLoot:
			return Loot(ctx, scientist, target.Fallen)
		case ActionArm:
			return Arm(ctx, target.Object)
		case ActionTakeControl:
			return Possess(ctx, scientist, target.Infected)
		}
	}

	return false
}

// canHoldDoor returns true if the doorway of a door can be asked to open (true) or to shut
// (false) as things stand: to open if it is not open already and is not locked, and to shut
// if it has been asked to open.
func canHoldDoor(ctx *World, door maps.EdgeRef, open bool) bool {
	component, ok := ctx.doorOn(door)
	if !ok || !component.Operated {
		return false
	}

	if open {
		return !component.Held && !component.Locked
	}

	return component.Held
}

// roverSwitchChoices returns whether the driver of a rover can open and shut the doorway of the
// nearest switch to it, if there is one in reach.
func roverSwitchChoices(ctx *World, rover entity.Entity) (canOpen, canClose bool) {
	found, ok := switchInReachOfRover(ctx, rover)
	if !ok {
		return false, false
	}

	return canHoldDoor(ctx, found.Door, true), canHoldDoor(ctx, found.Door, false)
}
