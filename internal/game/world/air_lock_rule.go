package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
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
// list in the place it takes in that order: a rule that overrides the others goes before them
// and Allows, and one that only adds a reason to wait goes after them and Refuses. A keycard is
// no rule: a rule would read the same for everyone who is asked, and a keycard is the choice
// Override of a door (OverrideDoor), which the opener carries out without asking these.
var airLockRules = []AirLockRule{
	otherDoorwayShut,
	chamberMatchesSide,
}

// chamberMatchesSide is the rule that keeps the air of a room with air in: a door of an air lock
// opens only while the air of the chamber is the same as that of the room on its side, within a
// margin, and both can be read. It refuses a door whose first place is Pressurize or
// Depressurize, and one whose room is emptying, filling, or evening out, or whose chamber is
// being brought to a pressure ([doorAir]).
func chamberMatchesSide(w *World, request DoorRequest) Verdict {
	if air := w.airOfDoorway(request.Lock, request.Doorway); air.action != ActionOpenDoor || !air.steady {
		return Refuse
	}

	return Pass
}

// otherDoorwayShut is the rule that keeps the air in: a door of an air lock does not open
// while a door of its other doorway is open, or has been asked to open and will be, so that
// the chamber is never open to both of the rooms it joins, however the two requests come. It
// does not shut a door that is open, which is not a door that is about to open: no door shuts
// on a body in it ([doorOpenerSystem]).
func otherDoorwayShut(w *World, request DoorRequest) Verdict {
	for _, edge := range request.Lock.Doorways[1-request.Doorway] {
		if w.doorOpen(edge) || w.doorAsked(edge) {
			return Refuse
		}
	}

	return Pass
}

// doorAsked returns true if the door on an edge of the map has been asked to open by hand and
// is not locked, so that the opener will open it whether or not it has yet.
func (w *World) doorAsked(edge maps.EdgeRef) bool {
	component, ok := w.doorOn(edge)
	return ok && component.Operated && component.Held && !component.Locked
}

// mayHold returns true if the door on an edge of the map can be asked to open (true) or to
// shut (false) as far as an air lock goes, which is the same for a request from a switch, the
// rover, or a test. A door of no air lock may always be asked. A door of one is asked to open
// only while the rules let it, and to shut only while nobody is in its doorway.
func (w *World) mayHold(edge maps.EdgeRef, open bool) bool {
	if _, _, ok := w.AirLockOf(edge); !ok {
		return true
	}

	if open {
		return w.MayOpen(edge, entity.Entity{})
	}

	return !w.doorwayOccupied(edge)
}

// doorwayOccupied returns true if a scientist or a rover is in the doorway of the door on an
// edge of the map, which is what keeps one of its doors from shutting.
func (w *World) doorwayOccupied(edge maps.EdgeRef) bool {
	first, last, ok := w.doorway(edge)
	if !ok {
		return false
	}

	for e := first; ; e = alongEdge(e, 1) {
		for _, door := range w.edgeBodies[e] {
			if !w.DoorComponentManager.HasComponent(door) {
				continue
			}

			doorPhysics, ok := w.PhysicsComponentManager.GetComponent(door)
			if !ok {
				continue
			}

			bounds := doorPhysics.Body.CoverBound()
			if w.anyBodyIn(w.ScientistCollection.Entities(), bounds) || w.anyBodyIn(w.RoverCollection.Entities(), bounds) {
				return true
			}
		}

		if e == last {
			break
		}
	}

	return false
}

// anyBodyIn returns true if the body of one of the entities overlaps some bounds.
func (w *World) anyBodyIn(entities []entity.Entity, bounds math.Rect) bool {
	for _, e := range entities {
		if physicsComponent, ok := w.PhysicsComponentManager.GetComponent(e); ok && physicsComponent.Body.CoverBound().Intersects(bounds) {
			return true
		}
	}

	return false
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
