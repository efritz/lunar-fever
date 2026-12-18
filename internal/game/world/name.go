package world

import (
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// NameOf returns what a thing that can be worked at is called, in a few words, for the interface
// to say what the player is working at: where a rover, its crate, the switch of its door, and the
// door itself are all within reach of each other, which of them the menu is for is not otherwise
// clear.
func NameOf(ctx *World, target Interactable) string {
	switch target.Kind {
	case InteractableDoorway:
		if _, ok := ctx.RoverDoorOf(target.Edge); ok {
			return "Rover door"
		}
		if ctx.IsAirLockDoor(target.Edge) {
			return "Air lock door"
		}

		return "Door"
	case InteractableSwitch:
		if _, ok := ctx.RoverDoorOf(switchOn(ctx, target.Tile).Door); ok {
			return "Rover door switch"
		}

		return "Door switch"
	case InteractableLocker:
		if locker, ok := ctx.lockerOn(target.Tile); ok {
			return locker.Name()
		}

		return "Receiving locker"
	case InteractableTerminal:
		return "Terminal"
	case InteractableAlarm:
		return "Alarm"
	case InteractableBreach:
		return "Hole in the wall"
	case InteractableRover:
		return "Rover"
	case InteractableFallen:
		return personNameOf(ctx, target.Entity, "dead", "Fallen scientist")
	case InteractableInfected:
		return personNameOf(ctx, target.Entity, "infected", "Infected scientist")
	case InteractableScientist:
		return personNameOf(ctx, target.Entity, "", "Scientist")
	case InteractableObject, InteractableCarried:
		return objectNameOf(ctx, target.Entity)
	}

	return ""
}

// personNameOf is the name of a scientist with what it is beside it, "Ines Varga, infected", and
// with its title before it where it has one, "Patient Zero Ines Varga, dead". A scientist with no
// name is called what it is, as the one that is asked for, unnamed.
func personNameOf(ctx *World, scientist entity.Entity, state, unnamed string) string {
	name, ok := TitledName(ctx, scientist)
	if !ok {
		return unnamed
	}

	if state == "" {
		return name
	}

	return name + ", " + state
}

// PatientZero returns the name of the first body of the player with its title, "Patient Zero Ines
// Varga", wherever the player is now, and false if no body has the title.
func PatientZero(ctx *World) (string, bool) {
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if component, ok := ctx.IdentityComponentManager.GetComponent(scientist); ok && component.Title == TitlePatientZero {
			return TitledName(ctx, scientist)
		}
	}

	return "", false
}

// objectNameOf is the name of the kind of an object. A badge that was issued to someone says whose
// it was and what it names, "Badge: freight handler, I. Varga", wherever it is now.
func objectNameOf(ctx *World, object entity.Entity) string {
	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object); ok {
		if objectComponent.Kind == ObjectBadge && objectComponent.IssuedTo != "" {
			return objectComponent.Kind.Name() + ": " + strings.ToLower(objectComponent.Role.Name()) + ", " + objectComponent.IssuedTo
		}

		return objectComponent.Kind.Name()
	}

	return "Object"
}

// crateToLoad returns the crate that a scientist would load into a rover from its menu: the one
// on the floor nearest its hull that they can load (CanLoad), the first of two as near.
func crateToLoad(ctx *World, scientist, rover entity.Entity) (entity.Entity, bool) {
	roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return entity.Entity{}, false
	}

	var (
		best     entity.Entity
		distance float32
		found    bool
	)

	for _, object := range ctx.ObjectCollection.Entities() {
		if !CanLoad(ctx, scientist, object, rover) {
			continue
		}

		objectPhysics, ok := ctx.PhysicsComponentManager.GetComponent(object)
		if !ok {
			continue
		}

		if d := distanceToHull(roverPhysics.Body, objectPhysics.Body.Position); !found || d < distance {
			best, distance, found = object, d, true
		}
	}

	return best, found
}
