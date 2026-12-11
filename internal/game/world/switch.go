package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// SwitchPairingDistance is how far from a switch the middle of a doorway can be for the switch
// to be paired with it, in units: six tiles.
const SwitchPairingDistance = float32(6 * constants.TileSize)

// Switch is the control of a doorway, a thing beside it that a scientist works at to open and
// close it. A doorway that has a switch is operated: it opens when someone chooses `Open`, and
// not when they come near it, which is how a rover, whose driver cannot stand at a door, gets
// through one. An air lock door is operated without one.
type Switch struct {
	// Tile is the tile the switch was placed on.
	Tile maps.Tile

	// Position is the middle of that tile.
	Position math.Vector

	// Door is the first of the doors of the doorway the switch is paired with.
	Door maps.EdgeRef
}

// SwitchProblem says why a tile that was to be a switch is not.
type SwitchProblem struct {
	Tile   maps.Tile
	Reason string
}

func (p SwitchProblem) Error() string {
	return fmt.Sprintf("the switch at row %d and column %d is not one: %s", p.Tile.Row, p.Tile.Col, p.Reason)
}

// AddSwitch places a switch on a tile and pairs it with the doorway whose middle is nearest to
// it, which must be within SwitchPairingDistance. The doors of that doorway are operated from
// then on. A doorway can have any number of switches. It returns a problem, and changes
// nothing, if no doorway is near. The bodies of the doors must be made already
// (CreateMapBodies).
func (w *World) AddSwitch(tile maps.Tile) error {
	position := maps.TileCenter(tile.Row, tile.Col)

	var nearest maps.EdgeRef
	nearestDistance, found := SwitchPairingDistance, false

	for _, door := range w.DoorCollection.Entities() {
		component, ok := w.DoorComponentManager.GetComponent(door)
		if !ok {
			continue
		}

		first, _, ok := w.doorway(component.Edge)
		if !ok || first != component.Edge {
			continue
		}

		center, _ := w.DoorwayCenter(first)
		if distance := center.Sub(position).Len(); distance < nearestDistance {
			nearest, nearestDistance, found = first, distance, true
		}
	}

	if !found {
		return SwitchProblem{Tile: tile, Reason: fmt.Sprintf("no doorway is within %d tiles of it", int(SwitchPairingDistance)/constants.TileSize)}
	}

	w.switches = append(w.switches, Switch{Tile: tile, Position: position, Door: nearest})
	w.setDoorwayOperated(nearest)
	w.refreshLockedNodes()

	return nil
}

// Switches returns the switches, in the order they were added.
func (w *World) Switches() []Switch {
	return w.switches
}

// setDoorwayOperated marks every door of a doorway as one that is operated.
func (w *World) setDoorwayOperated(edge maps.EdgeRef) {
	w.eachDoorOfDoorway(edge, func(component *DoorComponent) { component.Operated = true })
}

// refreshOperated makes the doors that are operated the air lock doors, those of a rover door
// that is not destroyed, and those of a doorway that has a switch paired with it, and no others.
// A door that stops being operated, as what a breach left of a rover door, is not held any
// longer. An air lock door whose chamber a breach has ended stays operated, and keeps what it
// was asked, but is no longer overridden, as there is no chamber whose rules it is opened past.
func (w *World) refreshOperated() {
	for _, door := range w.DoorCollection.Entities() {
		component, ok := w.DoorComponentManager.GetComponent(door)
		if !ok {
			continue
		}

		operated := false
		if rover, ok := w.roverDoorOf(component.Edge); ok {
			// What a breach left of a rover door is a doorway like any other, which a switch
			// still near it does not work.
			operated = rover.State != RoverDoorDestroyed
		} else if w.IsAirLockDoor(component.Edge) {
			// An air lock door is operated whether or not its air lock is one still
			operated = true
		} else if first, _, ok := w.doorway(component.Edge); ok {
			for _, candidate := range w.switches {
				if candidate.Door == first {
					operated = true
				}
			}
		}

		component.Operated = operated
		if _, _, ok := w.AirLockOf(component.Edge); !ok {
			component.Overridden = false
		}
		if !operated {
			component.Held = false
		}
	}

	w.refreshLockedNodes()
}

// SwitchInReach returns the nearest switch to a point, within Tuning.Body.InteractionReach,
// measured to the middle of its tile. The flag is false if none is.
func (w *World) SwitchInReach(from math.Vector) (Switch, bool) {
	var nearest Switch
	nearestDistance, found := w.Tuning.Body.InteractionReach, false

	for _, candidate := range w.switches {
		if distance := candidate.Position.Sub(from).Len(); distance < nearestDistance {
			nearest, nearestDistance, found = candidate, distance, true
		}
	}

	return nearest, found
}

// switchInReachOfRover returns the nearest switch to the collider of a rover.
func switchInReachOfRover(ctx *World, rover entity.Entity) (Switch, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return Switch{}, false
	}

	var nearest Switch
	nearestDistance, found := ctx.Tuning.Body.InteractionReach, false

	bound := physicsComponent.Body.CoverBound()
	for _, candidate := range ctx.switches {
		if distance := bound.DistanceTo(candidate.Position); distance < nearestDistance {
			nearest, nearestDistance, found = candidate, distance, true
		}
	}

	return nearest, found
}

// SetDoorHeld asks the doors of the doorway that has the door on an edge of the map to be open
// (true) or shut (false). A held door is open whoever is near it, and a door that is not held
// is shut unless someone is in it, which keeps it open until they are clear. It returns false,
// and does nothing, if no door stands on the edge, the doorway is not operated, or the doorway
// is locked and was asked to open. A door of an air lock is refused too when the rules of its
// chamber refuse it open, and when someone is in it and it was asked to shut.
func SetDoorHeld(ctx *World, edge maps.EdgeRef, held bool) bool {
	component, ok := ctx.doorOn(edge)
	if !ok || !component.Operated {
		return false
	}

	if held && component.Locked {
		return false
	}

	if !ctx.mayHold(edge, held) {
		return false
	}

	ctx.eachDoorOfDoorway(edge, func(component *DoorComponent) {
		component.Held = held
		component.Overridden = false
	})
	ctx.refreshLockedNodes()

	return true
}

// DoorHeld returns true if the doorway of the door on an edge of the map has been asked to be
// open.
func (w *World) DoorHeld(edge maps.EdgeRef) bool {
	component, ok := w.doorOn(edge)
	return ok && component.Held
}

// eachDoorOfDoorway calls a function with the component of every body of every door of the
// doorway that the door on an edge is part of.
func (w *World) eachDoorOfDoorway(edge maps.EdgeRef, visit func(*DoorComponent)) {
	first, last, ok := w.doorway(edge)
	if !ok {
		return
	}

	for e := first; ; e = alongEdge(e, 1) {
		for _, door := range w.edgeBodies[e] {
			if component, ok := w.DoorComponentManager.GetComponent(door); ok {
				visit(component)
			}
		}

		if e == last {
			break
		}
	}
}
