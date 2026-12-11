package world

import (
	"fmt"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// AirLock is a room between two doorways, the chamber, that the world keeps from having both
// doorways open at once, so that a body can go through it from a room with air to one without
// and the air does not follow. A doorway is one door, or doors side by side, which are one way
// through.
//
// An air lock is a room of the partition, and stays one only while the room has exactly two
// doorways: a breach that gives the chamber a third way out, or takes one away, ends it
// (refreshAirLocks). Its doors stay air lock doors (IsAirLockDoor) when it ends.
type AirLock struct {
	// Tile is the floor tile the air lock was placed on, which is in the chamber.
	Tile maps.Tile

	// Room is the chamber.
	Room rooms.ID

	// Doorways are the doors of the two doorways of the chamber, each in the order of its
	// edges along the wall.
	Doorways [2][]maps.EdgeRef
}

// airLockDoor says which air lock a door is a door of, and which of its two doorways.
type airLockDoor struct {
	lock *AirLock
	side int
}

// AirLockProblem says why a tile that was to be an air lock is not.
type AirLockProblem struct {
	Tile   maps.Tile
	Reason string
}

func (p AirLockProblem) Error() string {
	return fmt.Sprintf("the air lock at row %d and column %d is not one: %s", p.Tile.Row, p.Tile.Col, p.Reason)
}

// AddAirLock makes the room of a tile an air lock. The room must have exactly two
// doorways, so that it is a place that is passed through, and must not be one already. It
// returns a problem, and changes nothing, otherwise. The bodies of the doors must be made
// already (CreateMapBodies), which is how doors side by side are told from two doorways.
func (w *World) AddAirLock(tile maps.Tile) error {
	room := w.Rooms.At(tile.Row, tile.Col)
	if room == rooms.Outside {
		return AirLockProblem{Tile: tile, Reason: "the tile is not floor"}
	}

	for _, lock := range w.airLocks {
		if lock.Room == room {
			return AirLockProblem{Tile: tile, Reason: "its room is an air lock already"}
		}
	}

	doorways := w.doorwaysOf(room)
	if len(doorways) != 2 {
		return AirLockProblem{Tile: tile, Reason: fmt.Sprintf("its room has %d doorways and an air lock has two", len(doorways))}
	}

	// A door of an air lock is operated and no scientist holds it open by being near it, so
	// this keeps no door from opening any more. It is kept as a limit on the maps that are
	// made, and may go when a chamber of doors closer than this is wanted.
	first, _ := w.DoorwayCenter(doorways[0][0])
	second, _ := w.DoorwayCenter(doorways[1][0])
	if first.Sub(second).Len() <= 2*doorOpeningDistance {
		return AirLockProblem{Tile: tile, Reason: "its doorways are so close that someone between them is at both, and the second would never open"}
	}

	lock := &AirLock{Tile: tile, Room: room, Doorways: [2][]maps.EdgeRef{doorways[0], doorways[1]}}
	w.airLocks = append(w.airLocks, lock)
	w.markAirLockDoors(lock)
	w.findAirLockDoors()
	w.refreshOperated()

	return nil
}

// markAirLockDoors puts every body of every door of an air lock in the group of the air lock
// doors, where it stays for as long as it stands, whatever becomes of the air lock.
func (w *World) markAirLockDoors(lock *AirLock) {
	for _, doorway := range lock.Doorways {
		for _, edge := range doorway {
			for _, body := range w.edgeBodies[edge] {
				if w.DoorComponentManager.HasComponent(body) {
					w.GroupManager.AddGroup(body, constants.GroupAirLockDoor)
				}
			}
		}
	}
}

// IsAirLockDoor returns true if the door on an edge of the map is an air lock door: one that was
// made a door of an air lock (AddAirLock), whether or not that air lock is one still. An air lock
// door is operated for good, and opens when it is asked and not for someone near it. The rules of
// a chamber are asked of it only while it is a door of an air lock (AirLockOf).
func (w *World) IsAirLockDoor(edge maps.EdgeRef) bool {
	for _, body := range w.edgeBodies[edge] {
		if w.GroupManager.HasGroup(body, constants.GroupAirLockDoor) {
			return true
		}
	}

	return false
}

// AirLockDoorwayAt returns the first door of the doorway of air lock doors that a node of the
// navigation graph is, which is how an npc on its way through the graph tells that the next
// doorway is one that it has to open: a doorway of an air lock, or one that is left of an air
// lock a breach has ended. The flag is false for any other node.
func (w *World) AirLockDoorwayAt(node int) (maps.EdgeRef, bool) {
	if len(w.AirLockDoorCollection.Entities()) == 0 {
		return maps.EdgeRef{}, false
	}

	if w.airLockNodesBuild != w.navigation+1 {
		w.airLockNodesBuild = w.navigation + 1
		w.airLockNodes = map[int]maps.EdgeRef{}

		for _, door := range w.AirLockDoorCollection.Entities() {
			component, ok := w.DoorComponentManager.GetComponent(door)
			if !ok {
				continue
			}

			first, _, ok := w.doorway(component.Edge)
			if !ok {
				continue
			}

			from, to := component.Edge.Ends()
			middle := from.Add(to).Divs(2)
			for id, graphNode := range w.Base.NavigationGraph.Nodes {
				if graphNode.Door && math.BoundsOf(graphNode.Bound.Vertices...).Contains(middle) {
					w.airLockNodes[id] = first
				}
			}
		}
	}

	edge, ok := w.airLockNodes[node]
	return edge, ok
}

// AnyAirLockDoor returns true if some door of the base is an air lock door.
func (w *World) AnyAirLockDoor() bool {
	return len(w.AirLockDoorCollection.Entities()) > 0
}

// AirLocks returns the air locks, in the order they were added.
func (w *World) AirLocks() []*AirLock {
	return w.airLocks
}

// DoorwayOpen returns true if a door of one of the two doorways of an air lock (0 or 1) is
// open.
func (w *World) DoorwayOpen(lock *AirLock, doorway int) bool {
	return slices.ContainsFunc(lock.Doorways[doorway], w.doorOpen)
}

// AirLockOf returns the air lock that the door on an edge of the map is a door of, and
// which of its two doorways it is in (0 or 1). The flag is false for a door of no air lock.
func (w *World) AirLockOf(edge maps.EdgeRef) (lock *AirLock, doorway int, _ bool) {
	door, ok := w.airLockDoors[edge]
	return door.lock, door.side, ok
}

// doorwaysOf returns the doors of a room, grouped into the doorways they make, in the order
// of a scan down each column of the first of each. A door that leads from the room into
// itself is no way out of it, and is left out.
func (w *World) doorwaysOf(room rooms.ID) [][]maps.EdgeRef {
	var edges []maps.EdgeRef
	for _, portal := range w.Rooms.Portals() {
		if (portal.A == room || portal.B == room) && portal.A != portal.B {
			edges = append(edges, portal.EdgeRef)
		}
	}

	var doorways [][]maps.EdgeRef
	for _, edge := range edges {
		if slices.Contains(edges, alongEdge(edge, -1)) {
			continue
		}

		// The first of a run of doors side by side, which the scan of the portals found
		// in order.
		doorway := []maps.EdgeRef{edge}
		for next := alongEdge(edge, 1); slices.Contains(edges, next); next = alongEdge(next, 1) {
			doorway = append(doorway, next)
		}

		doorways = append(doorways, doorway)
	}

	return doorways
}

// findAirLockDoors lists the doors of every air lock by their edge.
func (w *World) findAirLockDoors() {
	w.airLockDoors = map[maps.EdgeRef]airLockDoor{}
	w.airLockNodesBuild = 0
	for _, lock := range w.airLocks {
		for side, doorway := range lock.Doorways {
			for _, edge := range doorway {
				w.airLockDoors[edge] = airLockDoor{lock: lock, side: side}
			}
		}
	}
}

// refreshAirLocks drops every air lock whose room has stopped being the place it was made
// for, after a breach has changed the rooms: one whose tile is in another room, or whose room
// no longer has two doorways. A room that has merged with another has the lowest of their ids
// (rooms.Partition.Update), so a chamber that has taken in a closet is the same room and
// still an air lock, with the doors it has now.
func (w *World) refreshAirLocks() {
	if len(w.airLocks) == 0 {
		return
	}

	kept := w.airLocks[:0]
	for _, lock := range w.airLocks {
		doorways := w.doorwaysOf(lock.Room)
		if w.Rooms.At(lock.Tile.Row, lock.Tile.Col) != lock.Room || len(doorways) != 2 {
			// A room that is no chamber any more is not held at a pressure
			w.Air.Release(lock.Room)
			continue
		}

		// A door of the chamber as it is now is an air lock door, as every door of an air lock is
		lock.Doorways = [2][]maps.EdgeRef{doorways[0], doorways[1]}
		w.markAirLockDoors(lock)
		kept = append(kept, lock)
	}

	for i := len(kept); i < len(w.airLocks); i++ {
		w.airLocks[i] = nil
	}
	w.airLocks = kept
	w.findAirLockDoors()
	w.refreshOperated()
}
