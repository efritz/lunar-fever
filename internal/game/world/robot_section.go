package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// RobotMayEnter returns true for a room that a robot goes into: any but the chamber of an air lock,
// whose doors it does not work.
func (w *World) RobotMayEnter(room rooms.ID) bool {
	return !w.IsAirLockRoom(room)
}

// DivideSections divides the rooms of the base among robots that start at the given points, so
// that each has a section of its own: every room that a robot may enter (enter) and that a walk
// reaches from where some robot starts is in the section of the robot nearest it by walk, and in no
// other. The room a robot starts in is its own, if it may enter it, unless a robot before it starts
// there too.
//
// The walk is measured as Partition.Route measures it, from door to door in straight lines: it is a
// search outward from every start at once over the crossings of the doors, the nearest crossing
// first, so that a room is the robot's that reaches it first. Of two as near, it is the robot that
// comes first, and then the crossing of the lower index, so the same base and starts always give the
// same sections. A walk passes only through rooms that may be entered, apart from the room it
// starts in. Each section is in the order of the ids of its rooms.
func DivideSections(ctx *World, starts []math.Vector, enter func(rooms.ID) bool) [][]rooms.ID {
	sections := make([][]rooms.ID, len(starts))

	highest := rooms.Outside
	for _, room := range ctx.Rooms.Rooms() {
		highest = max(highest, room.ID)
	}

	owner := make([]int, highest+1)
	for i := range owner {
		owner[i] = -1
	}

	may := func(room rooms.ID) bool { return room != rooms.Outside && (enter == nil || enter(room)) }

	firstRooms := make([]rooms.ID, len(starts))
	for i, start := range starts {
		firstRooms[i] = ctx.Rooms.AtPoint(start)
		if room := firstRooms[i]; may(room) && owner[room] < 0 {
			owner[room] = i
		}
	}

	// A step is the crossing of a portal into the room on one side of it, at twice its index for the
	// crossing into B and one more for that into A, as Route numbers them.
	portals := ctx.Rooms.Portals()
	into := func(i int) rooms.ID {
		if i%2 == 0 {
			return portals[i/2].B
		}
		return portals[i/2].A
	}
	out := func(i int) rooms.ID { return into(i ^ 1) }

	type step struct {
		length float32
		robot  int
		seen   bool
		done   bool
	}
	steps := make([]step, 2*len(portals))

	// less says whether one reach of a step comes before another: the shorter, and of two as long,
	// that of the robot that comes first.
	less := func(a, b step) bool {
		return a.length < b.length || (a.length == b.length && a.robot < b.robot)
	}

	reach := func(i int, length float32, robot int) {
		if room := into(i); out(i) == room || !may(room) {
			return
		}
		if reached := (step{length: length, robot: robot, seen: true}); !steps[i].done && (!steps[i].seen || less(reached, steps[i])) {
			steps[i] = reached
		}
	}

	for robot, start := range starts {
		if firstRooms[robot] == rooms.Outside {
			continue
		}

		for i := range steps {
			if out(i) == firstRooms[robot] {
				reach(i, portals[i/2].Center().Sub(start).Len(), robot)
			}
		}
	}

	for {
		// The nearest step not yet gone on from, and of two as near the first robot's, then the
		// step of the lower index
		current := -1
		for i := range steps {
			if steps[i].seen && !steps[i].done && (current < 0 || less(steps[i], steps[current])) {
				current = i
			}
		}
		if current < 0 {
			break
		}
		steps[current].done = true

		room := into(current)
		if owner[room] < 0 {
			owner[room] = steps[current].robot
		}

		center := portals[current/2].Center()
		for i := range steps {
			if out(i) == room {
				reach(i, steps[current].length+portals[i/2].Center().Sub(center).Len(), steps[current].robot)
			}
		}
	}

	for room := rooms.ID(1); room <= highest; room++ {
		if robot := owner[room]; robot >= 0 {
			if _, ok := ctx.Rooms.Room(room); ok {
				sections[robot] = append(sections[robot], room)
			}
		}
	}

	return sections
}
