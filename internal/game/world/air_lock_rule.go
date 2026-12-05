package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Verdict is what a rule says of a door that is about to open.
type Verdict int

const (
	// Pass says that the rule has nothing to say, and the next rule is asked.
	Pass Verdict = iota

	// Allow says that the door may open, whatever the rules after this one say.
	Allow

	// Refuse says that the door stays shut.
	Refuse
)

// DoorRequest is a door of an air lock that a scientist has come to, and that is shut.
type DoorRequest struct {
	// Lock is the air lock the door is a door of, and Doorway which of its two doorways
	// (0 or 1) the door is in.
	Lock    *AirLock
	Doorway int

	// Edge is the door, and Scientist is who is at it.
	Edge      maps.EdgeRef
	Scientist entity.Entity
}

// AirLockRule says whether a door of an air lock may open for a scientist who is at it. It
// is a function of the world and the request, and not of anything it keeps itself.
type AirLockRule func(w *World, request DoorRequest) Verdict

// airLockRules are the rules, in the order they are asked. The first that does not Pass
// decides, and a door that every rule passes opens. A rule is added by putting it in this
// list in the place it takes in that order: a rule that overrides the others, such as a
// keycard that lets its holder through whichever door is open, goes before them and Allows,
// and one that only adds a reason to wait goes after them and Refuses.
var airLockRules = []AirLockRule{
	otherDoorwayShut,
}

// otherDoorwayShut is the rule that keeps the air in: a door of an air lock does not open
// while a door of its other doorway is open, so that the chamber is never open to both of
// the rooms it joins. It does not shut a door that is open, which is not a door that is about
// to open: no door shuts on a body in it ([doorOpenerSystem]).
func otherDoorwayShut(w *World, request DoorRequest) Verdict {
	for _, edge := range request.Lock.Doorways[1-request.Doorway] {
		if w.doorOpen(edge) {
			return Refuse
		}
	}

	return Pass
}

// MayOpen returns true if the door on an edge of the map may open for a scientist who has
// come to it. A door that is no door of an air lock always may. It is asked of a door that
// is shut, and the rules decide it from the doors as they are now, so a door that has
// opened this update is seen by the doors that are asked after it.
func (w *World) MayOpen(edge maps.EdgeRef, scientist entity.Entity) bool {
	lock, doorway, ok := w.AirLockOf(edge)
	if !ok {
		return true
	}

	request := DoorRequest{Lock: lock, Doorway: doorway, Edge: edge, Scientist: scientist}
	for _, rule := range airLockRules {
		switch rule(w, request) {
		case Allow:
			return true
		case Refuse:
			return false
		}
	}

	return true
}

// doorOpen returns true if the door on an edge of the map is open, which is a body of it
// with its collisions off ([doorOpenerSystem]).
func (w *World) doorOpen(edge maps.EdgeRef) bool {
	for _, entity := range w.edgeBodies[edge] {
		if !w.DoorComponentManager.HasComponent(entity) {
			continue
		}

		if physicsComponent, ok := w.PhysicsComponentManager.GetComponent(entity); ok && physicsComponent.CollisionsDisabled {
			return true
		}
	}

	return false
}
