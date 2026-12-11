package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// DoorComponent is what is recorded of a body of a door. A door between two floor tiles has
// a body on each, and both say the same.
type DoorComponent struct {
	// Edge is the edge of the map that the door stands on.
	Edge maps.EdgeRef

	// Locked is true for a door that opens for nobody.
	Locked bool

	// Refused is true while a scientist is at a door of an air lock that the rules do not let
	// open. It is not a lock: the player's lock does not set it and their unlock does not
	// clear it, and the door opens as soon as the rules allow it.
	Refused bool

	// Operated is true for a door of a doorway that has a switch, and for an air lock door
	// (World.IsAirLockDoor), whether or not its air lock is one still. It opens when it is held
	// (SetDoorHeld) and not when someone comes near it.
	Operated bool

	// Held is true while an operated door has been asked to be open. A held door is open
	// whoever is near it.
	Held bool

	// Overridden is true while a held door of an air lock was opened by a keycard (OverrideDoor).
	// The opener opens it without asking the rules, and shutting it (SetDoorHeld) clears it.
	Overridden bool
}

// DoorOpenedEvent says that the door on an edge of the map has opened, and for whom. It is
// announced once for a door, and not once for each body it has, on the update that opens it.
type DoorOpenedEvent struct {
	maps.EdgeRef

	// By is the scientist it opened for: the first of those at it.
	By entity.Entity
}

// DoorShutEvent says that the door on an edge of the map has shut, on the update that shuts it.
type DoorShutEvent struct {
	maps.EdgeRef
}

// DoorRefusedEvent says that a scientist asked a door of an air lock for what it refuses: to
// open while the rules keep it shut, or to shut while someone is in its doorway. It is announced
// each time they ask, which an npc waiting at a door does on every update, so a subscriber that
// makes a noise of it keeps it from being one on every update.
type DoorRefusedEvent struct {
	maps.EdgeRef

	// By is the scientist who asked.
	By entity.Entity
}

type DoorComponentType struct{}

var doorComponentType = DoorComponentType{}

func (c *DoorComponent) ComponentType() DoorComponentType {
	return doorComponentType
}

// SetDoorLocked locks or unlocks the door on an edge of the map, along with the doors that
// stand side by side with it: they are one doorway, and the navigation mesh has one node for
// all of it. It returns false, and does nothing, if no door stands on the edge.
//
// A locked door opens for nobody, and no npc plans its way through it.
func SetDoorLocked(ctx *World, edge maps.EdgeRef, locked bool) bool {
	first, last, ok := ctx.doorway(edge)
	if !ok {
		return false
	}

	for e := first; ; e = alongEdge(e, 1) {
		for _, entity := range ctx.edgeBodies[e] {
			if component, ok := ctx.DoorComponentManager.GetComponent(entity); ok {
				component.Locked = locked
			}
		}

		if e == last {
			break
		}
	}

	ctx.lockedNodes = ctx.findLockedNodes()
	ctx.locks++

	return true
}

// DoorLocked returns true if the door on an edge of the map is locked.
func (w *World) DoorLocked(edge maps.EdgeRef) bool {
	component, ok := w.doorOn(edge)
	return ok && component.Locked
}

// NodeLocked returns true if a node of the navigation graph is a doorway whose door is
// locked.
func (w *World) NodeLocked(node int) bool {
	return node < len(w.lockedNodes) && w.lockedNodes[node]
}

// AnyDoorLocked returns true if some door of the base is locked.
func (w *World) AnyDoorLocked() bool {
	return len(w.lockedNodes) > 0
}

// DoorwayCenter returns the middle of the doorway that the door on an edge of the map is
// part of. The flag is false if no door stands on the edge.
func (w *World) DoorwayCenter(edge maps.EdgeRef) (math.Vector, bool) {
	first, last, ok := w.doorway(edge)
	if !ok {
		return math.Vector{}, false
	}

	from, _ := first.Ends()
	_, to := last.Ends()
	return from.Add(to).Divs(2), true
}

// doorOn returns what is recorded of the door on an edge of the map.
func (w *World) doorOn(edge maps.EdgeRef) (*DoorComponent, bool) {
	for _, entity := range w.edgeBodies[edge] {
		if component, ok := w.DoorComponentManager.GetComponent(entity); ok {
			return component, true
		}
	}

	return nil, false
}

// doorway returns the first and last of the doors that stand side by side with the door on
// an edge of the map, that door among them: left to right for doors on south edges, and top
// to bottom for doors on east edges.
func (w *World) doorway(edge maps.EdgeRef) (first, last maps.EdgeRef, _ bool) {
	if _, ok := w.doorOn(edge); !ok {
		return first, last, false
	}

	first, last = edge, edge
	for {
		before := alongEdge(first, -1)
		if _, ok := w.doorOn(before); !ok {
			break
		}
		first = before
	}
	for {
		after := alongEdge(last, 1)
		if _, ok := w.doorOn(after); !ok {
			break
		}
		last = after
	}

	return first, last, true
}

// shutBySwitch returns true if a door is one of a doorway that a switch operates, that is no
// air lock door, and that nobody has asked to be open. Its door is worked at the switch, which
// an npc does not walk to on its way, so an npc plans around it. An air lock door is opened at
// the door, which an npc does on its way.
func (w *World) shutBySwitch(component *DoorComponent) bool {
	if !component.Operated {
		return false
	}

	// A rover door is planned through only once it is open, whatever it has been asked: it is
	// solid while it opens.
	if door, ok := w.roverDoorOf(component.Edge); ok && door.State != RoverDoorDestroyed {
		return door.State != RoverDoorOpen
	}

	if component.Held {
		return false
	}

	if w.IsAirLockDoor(component.Edge) {
		return false
	}

	first, _, ok := w.doorway(component.Edge)
	if !ok {
		return false
	}

	for _, candidate := range w.switches {
		if candidate.Door == first {
			return true
		}
	}

	return false
}

// refreshLockedNodes works out the nodes no npc plans through again, and counts it as a change
// of the locks if they are not as they were.
func (w *World) refreshLockedNodes() {
	locked := w.findLockedNodes()
	if slices.Equal(locked, w.lockedNodes) {
		return
	}

	w.lockedNodes = locked
	w.locks++
}

// alongEdge returns the edge a number of tiles along the line that an edge lies on.
func alongEdge(edge maps.EdgeRef, tiles int) maps.EdgeRef {
	if edge.Edge == maps.EastEdge {
		edge.Row += tiles
	} else {
		edge.Col += tiles
	}

	return edge
}

// findLockedNodes returns, by the id of its node, whether each doorway of the navigation
// graph is one that no npc plans its way through: it has a locked door in it, or it is
// operated by a switch (and is no air lock door) and is not held open. It is nil when there is
// none, which is nearly always. The mesh numbers its nodes afresh when it is built, so this is
// worked out again then, and it is worked out again when a lock or a switch changes.
func (w *World) findLockedNodes() []bool {
	var locked []bool

	for _, entity := range w.DoorCollection.Entities() {
		component, ok := w.DoorComponentManager.GetComponent(entity)
		if !ok || (!component.Locked && !w.shutBySwitch(component)) {
			continue
		}

		from, to := component.Edge.Ends()
		middle := from.Add(to).Divs(2)

		for id, node := range w.Base.NavigationGraph.Nodes {
			if node.Door && math.BoundsOf(node.Bound.Vertices...).Contains(middle) {
				if locked == nil {
					locked = make([]bool, len(w.Base.NavigationGraph.Nodes))
				}
				locked[id] = true
			}
		}
	}

	return locked
}
