package world

import (
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// doorAir is the state of a door of an air lock that the air decides: the pressure of the
// chamber against that of the room on the door's side.
type doorAir struct {
	// action is what the first place of the door's ring does: Open while the two pressures are
	// the same within a margin (Tuning.Air.MatchMargin), Pressurize while the chamber is below
	// the room, and Depressurize while it is above it.
	action Action

	// steady is false while the pressure of either cannot be read: the room is emptying,
	// filling, or evening out with another, or the chamber is being brought to a pressure. The
	// door stays shut, whatever action reads.
	steady bool

	// room is the room on the door's side, and target its pressure.
	room   rooms.ID
	target float32
}

// airOfDoor returns the state of the door on an edge of the map, which is false for a door of no
// air lock.
func (w *World) airOfDoor(edge maps.EdgeRef) (doorAir, bool) {
	lock, doorway, ok := w.AirLockOf(edge)
	if !ok {
		return doorAir{}, false
	}

	return w.airOfDoorway(lock, doorway), true
}

// DoorAir is what the air says of a door of an air lock, for a door that is drawn.
type DoorAir int

const (
	// DoorAirMatched is a door whose chamber and room are at the same pressure, within a margin:
	// the first place of its ring is Open.
	DoorAirMatched DoorAir = iota

	// DoorAirDiffers is a door whose chamber is above or below the room: the first place is
	// Pressurize or Depressurize.
	DoorAirDiffers

	// DoorAirCycling is a door whose chamber is being brought to a pressure.
	DoorAirCycling

	// DoorAirUnsteady is a door whose room, or chamber, is emptying, filling, or evening out, so
	// there is no pressure to read yet.
	DoorAirUnsteady
)

// AirLockDoorAir returns what the air says of the door on an edge of the map. The flag is false
// for a door of no air lock.
func (w *World) AirLockDoorAir(edge maps.EdgeRef) (DoorAir, bool) {
	lock, doorway, ok := w.AirLockOf(edge)
	if !ok {
		return DoorAirMatched, false
	}

	state := w.airOfDoorway(lock, doorway)
	switch {
	case w.Air.Cycling(lock.Room):
		return DoorAirCycling, true
	case !state.steady:
		return DoorAirUnsteady, true
	case state.action != ActionOpenDoor:
		return DoorAirDiffers, true
	}

	return DoorAirMatched, true
}

// AirLockFirstAction returns what the third place of the ring of the door on an edge of the map
// does now: Open, Pressurize, or Depressurize. It is Open for a door of no air lock.
func (w *World) AirLockFirstAction(edge maps.EdgeRef) Action {
	if air, ok := w.airOfDoor(edge); ok {
		return air.action
	}

	return ActionOpenDoor
}

// airOfDoorway returns the state of the doors of one of the two doorways of an air lock.
func (w *World) airOfDoorway(lock *AirLock, doorway int) doorAir {
	room := w.beyondRoom(lock, doorway)
	chamber, beyond := w.Air.RoomState(lock.Room).Pressure, w.Air.RoomState(room).Pressure
	margin := w.Tuning.Air.MatchMargin

	state := doorAir{action: ActionOpenDoor, room: room, target: beyond}
	switch {
	case chamber-beyond > margin:
		state.action = ActionDepressurizeDoor
	case beyond-chamber > margin:
		state.action = ActionPressurizeDoor
	}

	state.steady = w.Air.Steady(lock.Room) && w.Air.Steady(room)
	return state
}

// beyondRoom returns the room on the far side of a doorway of an air lock from its chamber, which
// is the outside for a doorway that opens onto no room.
func (w *World) beyondRoom(lock *AirLock, doorway int) rooms.ID {
	edge := lock.Doorways[doorway][0]

	for _, portal := range w.Rooms.Portals() {
		if portal.EdgeRef != edge {
			continue
		}

		if portal.A == lock.Room {
			return portal.B
		}

		return portal.A
	}

	return rooms.Outside
}

// canCycleChamber returns true if the door on an edge of the map is one whose first place is
// Pressurize or Depressurize, and the chamber can be brought to the pressure of its side now:
// both of its doorways are shut and the door is not locked, the room on the door's side is
// steady, and the chamber is not being brought to a pressure already. A chamber that is only
// refilling can be, which is how one is brought to the air of the base without waiting.
func (w *World) canCycleChamber(edge maps.EdgeRef) bool {
	lock, doorway, ok := w.AirLockOf(edge)
	if !ok {
		return false
	}

	component, ok := w.doorOn(edge)
	if !ok || component.Locked {
		return false
	}

	state := w.airOfDoorway(lock, doorway)
	if state.action == ActionOpenDoor || w.Air.Cycling(lock.Room) || !w.Air.Steady(state.room) {
		return false
	}

	for _, doors := range lock.Doorways {
		for _, door := range doors {
			if w.doorOpen(door) || w.doorAsked(door) {
				return false
			}
		}
	}

	return true
}

// CycleChamber starts bringing the chamber of the air lock that the door on an edge of the map is
// a door of to the pressure of the room on the door's side, over a few seconds
// (Tuning.Air.CycleMs). It returns false, and does nothing, if the door's first place is not
// Pressurize or Depressurize, or it is grey (canCycleChamber).
func (w *World) CycleChamber(edge maps.EdgeRef) bool {
	if !w.canCycleChamber(edge) {
		return false
	}

	lock, doorway, _ := w.AirLockOf(edge)
	return w.Air.Hold(lock.Room, w.airOfDoorway(lock, doorway).target)
}

// releaseOpenChambers lets the air of a chamber with a door open be as the rooms it joins make it:
// what a pressurize or depressurize held is over once a door has opened.
func (w *World) releaseOpenChambers() {
	for _, lock := range w.airLocks {
		if w.DoorwayOpen(lock, 0) || w.DoorwayOpen(lock, 1) {
			w.Air.Release(lock.Room)
		}
	}
}
