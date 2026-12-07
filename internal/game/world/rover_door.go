package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// RoverDoorTuning is how long a rover door takes from one state to the next, as a group of the
// world's Tuning, in milliseconds.
type RoverDoorTuning struct {
	// OpeningMs is how long a door that has been asked to open is shut and moving before it is
	// open, and ClosingMs how long a door that is shutting stays passable before it is shut.
	OpeningMs int64
	ClosingMs int64
}

// DefaultRoverDoorTuning returns the times a rover door was tuned to by hand: a second, which is
// long enough to be seen and short enough that a driver is not left waiting.
func DefaultRoverDoorTuning() RoverDoorTuning {
	return RoverDoorTuning{OpeningMs: 1000, ClosingMs: 1000}
}

// RoverDoorState is where a rover door is between shut and open.
type RoverDoorState int

const (
	// RoverDoorShut is a door that is shut, and solid.
	RoverDoorShut RoverDoorState = iota

	// RoverDoorOpening is a door that has been asked to open and is not yet open. It is solid:
	// nothing passes a door that is partway open, so a rover is never caught by one.
	RoverDoorOpening

	// RoverDoorOpen is a door that is open, which a body can pass.
	RoverDoorOpen

	// RoverDoorClosing is a door that has been let go of and is shutting. It stays passable
	// until it is shut, and does not shut while a body is in it, or when it is asked to open
	// again, which opens it at once.
	RoverDoorClosing

	// RoverDoorDestroyed is a door that a breach has taken a part of. It has no states from then
	// on: what is left of its doorway is a doorway like any other, and its switch works nothing.
	RoverDoorDestroyed
)

var roverDoorStateNames = [...]string{"shut", "opening", "open", "closing", "destroyed"}

// String returns the name of the state, in lower case.
func (s RoverDoorState) String() string {
	if s < 0 || int(s) >= len(roverDoorStateNames) {
		return "unknown"
	}

	return roverDoorStateNames[s]
}

// Passable returns true for the states in which a body can go through the door.
func (s RoverDoorState) Passable() bool {
	return s == RoverDoorOpen || s == RoverDoorClosing
}

// RoverDoor is the door of a bay: a doorway wide enough for a rover, with a state of its own,
// worked from its switches. It stands on the doors side by side that the rooms, the air, and the
// mesh see as one doorway, and is no air lock's: nothing guards its air, as a bay is a zone with
// no air, so it opens and shuts whenever it is asked, unless a breach has destroyed it.
type RoverDoor struct {
	// Tile is the floor tile the rover door was placed on, which has a door of the doorway on
	// one of its edges.
	Tile maps.Tile

	// Doors are the doors of the doorway as it was placed, left to right or top to bottom.
	Doors []maps.EdgeRef

	// State is where the door is, and ElapsedMs how long it has been opening or closing.
	State     RoverDoorState
	ElapsedMs int64
}

// RoverDoorProblem says why a tile that was to be a rover door is not one.
type RoverDoorProblem struct {
	Tile   maps.Tile
	Reason string
}

func (p RoverDoorProblem) Error() string {
	return fmt.Sprintf("the rover door at row %d and column %d is not one: %s", p.Tile.Row, p.Tile.Col, p.Reason)
}

// AddRoverDoor makes the doorway beside a tile a rover door. The tile must be floor and have a
// door on one of its four edges, the first of them in the order north, south, west, east, and
// the doorway must be no air lock's and no rover door already. It returns a problem, and changes
// nothing, otherwise. The bodies of the doors must be made already (CreateMapBodies). A rover
// door is operated, and so is shut until its switch asks for it to open.
func (w *World) AddRoverDoor(tile maps.Tile) error {
	if !w.TileMap.GetBit(tile.Row, tile.Col, maps.FloorBit) {
		return RoverDoorProblem{Tile: tile, Reason: "the tile is not floor"}
	}

	var edge maps.EdgeRef
	found := false

	for _, side := range maps.TileSides {
		candidate := maps.EdgeOnSide(tile, side)
		if _, ok := w.doorOn(candidate); ok {
			edge, found = candidate, true
			break
		}
	}

	if !found {
		return RoverDoorProblem{Tile: tile, Reason: "no door stands on an edge of the tile"}
	}

	if _, _, ok := w.AirLockOf(edge); ok {
		return RoverDoorProblem{Tile: tile, Reason: "its doorway is an air lock's"}
	}

	first, last, _ := w.doorway(edge)
	if _, ok := w.roverDoorOf(first); ok {
		return RoverDoorProblem{Tile: tile, Reason: "its doorway is a rover door already"}
	}

	door := &RoverDoor{Tile: tile}
	for e := first; ; e = alongEdge(e, 1) {
		door.Doors = append(door.Doors, e)
		if e == last {
			break
		}
	}

	w.roverDoors = append(w.roverDoors, door)
	w.refreshOperated()

	return nil
}

// RoverDoors returns the rover doors, in the order they were added.
func (w *World) RoverDoors() []*RoverDoor {
	return w.roverDoors
}

// RoverDoorOf returns the rover door that the door on an edge of the map is a door of, and
// false if it is no rover door's. A destroyed rover door is still the rover door of the doors
// it had.
func (w *World) RoverDoorOf(edge maps.EdgeRef) (*RoverDoor, bool) {
	return w.roverDoorOf(edge)
}

func (w *World) roverDoorOf(edge maps.EdgeRef) (*RoverDoor, bool) {
	for _, door := range w.roverDoors {
		for _, candidate := range door.Doors {
			if candidate == edge {
				return door, true
			}
		}
	}

	return nil, false
}

// RoverDoorNear returns the rover door whose doorway has its middle nearest a point, within a
// distance, whatever state it is in.
func (w *World) RoverDoorNear(point math.Vector, within float32) (*RoverDoor, bool) {
	var nearest *RoverDoor

	for _, door := range w.roverDoors {
		from, _ := door.Doors[0].Ends()
		_, to := door.Doors[len(door.Doors)-1].Ends()

		if distance := from.Add(to).Divs(2).Sub(point).Len(); distance < within {
			nearest, within = door, distance
		}
	}

	return nearest, nearest != nil
}

// RoverDoorState returns the state of the rover door that the door on an edge is a door of. The
// flag is false if it is no rover door's.
func (w *World) RoverDoorState(edge maps.EdgeRef) (RoverDoorState, bool) {
	door, ok := w.roverDoorOf(edge)
	if !ok {
		return RoverDoorShut, false
	}

	return door.State, true
}

// destroyRoverDoor makes the rover door that has a door on an edge destroyed, as a breach of
// that door does. It returns true if the rover door was not destroyed already.
func (w *World) destroyRoverDoor(edge maps.EdgeRef) bool {
	door, ok := w.roverDoorOf(edge)
	if !ok || door.State == RoverDoorDestroyed {
		return false
	}

	door.State, door.ElapsedMs = RoverDoorDestroyed, 0
	return true
}

// stepRoverDoors takes each rover door that is not destroyed from one state to the next, once
// for an update of the time given. A door is asked to open while its doors are held and not
// locked, and no door shuts on a body in it. It is run by the door opener, which then opens and
// shuts the bodies of the doors as the state says.
func (w *World) stepRoverDoors(elapsedMs int64) {
	changed := false

	for _, door := range w.roverDoors {
		if door.State == RoverDoorDestroyed {
			continue
		}

		component, ok := w.doorOn(door.Doors[0])
		if !ok {
			continue
		}

		asked := component.Held && !component.Locked
		before := door.State

		switch door.State {
		case RoverDoorShut:
			if asked {
				door.State, door.ElapsedMs = RoverDoorOpening, 0
			}
		case RoverDoorOpening:
			door.ElapsedMs += elapsedMs

			switch {
			case !asked:
				door.State, door.ElapsedMs = RoverDoorShut, 0
			case door.ElapsedMs >= w.Tuning.RoverDoor.OpeningMs:
				door.State, door.ElapsedMs = RoverDoorOpen, 0
			}
		case RoverDoorOpen:
			if !asked && !w.doorwayOccupied(door.Doors[0]) {
				door.State, door.ElapsedMs = RoverDoorClosing, 0
			}
		case RoverDoorClosing:
			switch {
			case asked:
				door.State, door.ElapsedMs = RoverDoorOpen, 0
			case w.doorwayOccupied(door.Doors[0]):
				door.ElapsedMs = 0
			default:
				door.ElapsedMs += elapsedMs
				if door.ElapsedMs >= w.Tuning.RoverDoor.ClosingMs {
					door.State, door.ElapsedMs = RoverDoorShut, 0
				}
			}
		}

		changed = changed || door.State != before
	}

	if changed {
		// Npcs plan through a rover door only while it is open.
		w.refreshLockedNodes()
	}
}
