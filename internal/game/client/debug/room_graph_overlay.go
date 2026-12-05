package debug

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

const (
	// roomNodeSize is the side of the square that stands for a room in the graph over the
	// rooms.
	roomNodeSize = float32(8)

	// roomNodeGap is how far the square stands clear of the plate of the room's label.
	roomNodeGap = float32(2)

	// roomLinkThickness is as thin as the lines of the navigation graph, which the links
	// are drawn among.
	roomLinkThickness = float32(1)

	// roomRouteThickness is twice that of the path of waypoints drawn over a route, so the
	// route shows on both sides of the path where the two run together.
	roomRouteThickness = float32(4)

	// forbiddenMarkSize is how long each stroke of the cross on a room an npc may not enter
	// is, which is enough to reach past the corners of the node it is drawn on.
	forbiddenMarkSize = float32(18)

	// forbiddenMarkThickness is how wide each stroke of the cross is.
	forbiddenMarkThickness = float32(3)
)

// roomGraphColor returns the color of the links and nodes of the graph over the rooms. It
// is dull and partly clear, so that the red of the navigation graph, the white of the
// portals, and the paths of the npcs all stand out against it.
func roomGraphColor() rendering.Color {
	return rendering.Color{R: 0.78, G: 0.74, B: 0.45, A: 0.6}
}

// ventLinkColor returns the color of a vent in the graph over the rooms, the grey of its
// grate in the editor, so that it is told from the doors' links, which are dull yellow.
func ventLinkColor() rendering.Color {
	grate := maprender.ItemColor(maps.ItemVent)
	return rendering.Color{R: grate.R, G: grate.G, B: grate.B, A: 0.8}
}

// roomRouteColor returns the color of the rooms an npc is going through, and of the marks
// on the rooms it may not enter. No other part of the overlay is violet: the waypoints are
// cyan, the forces of the air magenta, and the holes in the hull amber.
func roomRouteColor() rendering.Color {
	return rendering.Color{R: 0.68, G: 0.45, B: 1, A: 0.85}
}

// roomNode returns where a room stands in the graph over the rooms: on its anchor tile,
// above the middle by enough that the label written on the middle of that tile does not
// cover it.
func roomNode(room rooms.Room) math.Vector {
	center := maps.TileCenter(room.Anchor.Row, room.Anchor.Col)
	center.Y -= labelHeight/2 + roomNodeGap + roomNodeSize/2

	return center
}

// roomLink is one edge of the graph over the rooms: the way from one room to another by a
// door, bent at the door.
type roomLink struct {
	A, Door, B math.Vector
}

// portalLink returns the link a portal makes in the graph over the rooms. A portal with the
// same room on both sides makes none: once the wall between two rooms is gone, a door
// between them joins the room that is left to itself.
func portalLink(partition *rooms.Partition, portal rooms.Portal) (roomLink, bool) {
	if portal.A == portal.B {
		return roomLink{}, false
	}

	a, ok := partition.Room(portal.A)
	if !ok {
		return roomLink{}, false
	}

	b, ok := partition.Room(portal.B)
	if !ok {
		return roomLink{}, false
	}

	return roomLink{A: roomNode(a), Door: portal.Center(), B: roomNode(b)}, true
}

// firstLinkOf returns true if the portal at the given index is the first, in the order of
// the portals, to link the given room to another. Each room that has a link has exactly one
// such portal, which is what its node is drawn with.
func firstLinkOf(portals []rooms.Portal, index int, id rooms.ID) bool {
	for _, portal := range portals[:index] {
		if portal.A != portal.B && (portal.A == id || portal.B == id) {
			return false
		}
	}

	return true
}

// routePortal returns the portal between two rooms that is nearest the given point in a
// straight line, and the first such in the order of the portals if several are as near. The
// flag is false if no portal joins the two.
//
// A route names rooms and not doors, so where rooms are joined by more than one door this
// is a guess at the door taken: the one that adds least to the line drawn so far.
func routePortal(portals []rooms.Portal, from, to rooms.ID, previous math.Vector) (rooms.Portal, bool) {
	// A door with the room on both sides of it is not a way out of the room.
	if from == to {
		return rooms.Portal{}, false
	}

	best, bestDistance := -1, float32(0)
	for i, portal := range portals {
		if (portal.A != from || portal.B != to) && (portal.A != to || portal.B != from) {
			continue
		}

		if distance := portal.Center().Sub(previous).Len(); best < 0 || distance < bestDistance {
			best, bestDistance = i, distance
		}
	}

	if best < 0 {
		return rooms.Portal{}, false
	}

	return portals[best], true
}

// appendRoutePoints adds to points the line that shows a route through the rooms: from
// where the body is, through a door between each room of the route and the next, to the
// target. It returns the longer slice.
func appendRoutePoints(points []math.Vector, portals []rooms.Portal, route []rooms.ID, from, target math.Vector) []math.Vector {
	points = append(points, from)

	previous := from
	for i := 1; i < len(route); i++ {
		portal, ok := routePortal(portals, route[i-1], route[i], previous)
		if !ok {
			// The partition gave the route, so it has such a portal. Were it not to, the
			// line goes on to the next door it does have.
			continue
		}

		previous = portal.Center()
		points = append(points, previous)
	}

	return append(points, target)
}

// appendForbiddenRooms adds to ids each room with a door to another room that canEnter
// returns false for, once each and in the order the portals come to them. It returns the
// longer slice.
//
// A room with no such door is left out. Nothing can enter it whatever it is allowed, so a
// mark on it would say nothing, and leaving it out finds the rooms without a list of every
// room, which the partition would allocate.
func appendForbiddenRooms(ids []rooms.ID, portals []rooms.Portal, canEnter func(rooms.ID) bool) []rooms.ID {
	start := len(ids)
	add := func(id rooms.ID) {
		if canEnter(id) {
			return
		}

		for _, seen := range ids[start:] {
			if seen == id {
				return
			}
		}

		ids = append(ids, id)
	}

	for _, portal := range portals {
		if portal.A == portal.B {
			continue
		}

		add(portal.A)
		add(portal.B)
	}

	return ids
}
