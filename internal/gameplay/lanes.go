package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

const (
	// laneWidth is the least width of navigation mesh in which two npcs can pass one another.
	// A stretch of mesh narrower than this is a lane: npcs can go through it only in single
	// file, so two that enter from opposite ends cannot get past each other.
	laneWidth = 2 * maps.AgentRadius

	// laneProbeStep is the spacing of the points used to measure the width of the mesh.
	laneProbeStep = float32(4)

	// laneRequestDistance is how far along its path from the mouth of a lane an npc claims
	// the lane for the way it is going.
	laneRequestDistance = float32(160)

	// backOutDelayMs is how long an npc in a lane stays stopped by one coming the other way
	// before one of the two backs out.
	backOutDelayMs = int64(500)

	// standoffDelayMs is how long two npcs in the open stay stopped by each other before one
	// of them gets out of the way.
	standoffDelayMs = int64(1000)

	// laneStandoff is how far short of the mouth of a lane an npc waits while npcs are
	// coming through the other way, so that they have room to get out past it.
	laneStandoff = float32(96)

	// lanePointTolerance is how far apart two ends of a lane may be and still be the same.
	lanePointTolerance = float32(16)
)

// laneMap divides the narrow parts of a navigation graph into lanes. Each doorway is a lane,
// and so is each set of connected triangles that are too narrow for two npcs to pass, such
// as those of a one-tile corridor.
type laneMap struct {
	graph     *maps.NavigationGraph
	laneOf    map[int]int
	crossings map[[2]int]maps.Edge
}

func newLaneMap(base *maps.Base) *laneMap {
	graph := base.NavigationGraph

	var triangles []maps.Bound
	for _, room := range base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) == 3 {
				triangles = append(triangles, bound)
			}
		}
	}

	onMesh := func(point math.Vector) bool {
		for _, bound := range triangles {
			if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= walkableTolerance {
				return true
			}
		}

		return false
	}

	// Maps are made of square tiles, so the mesh is narrowest along one of the two axes
	narrow := func(point math.Vector) bool {
		for _, axis := range []math.Vector{{X: 1}, {Y: 1}} {
			width := float32(0)
			for _, side := range []float32{+1, -1} {
				for reach := laneProbeStep; reach <= laneWidth && onMesh(point.Add(axis.Muls(side*reach))); reach += laneProbeStep {
					width += laneProbeStep
				}
			}

			if width < laneWidth {
				return true
			}
		}

		return false
	}

	// Triangles do not straddle the mouth of a corridor, so one is as narrow as its middle
	laneOf := map[int]int{}
	for id, node := range graph.Nodes {
		if node.Door || (len(node.Bound.Vertices) == 3 && narrow(node.Center)) {
			laneOf[id] = id
		}
	}

	// Give connected narrow triangles the same lane, named for the smallest of their ids. A
	// doorway stays a lane of its own, so that npcs going through it into a corridor do not
	// hold up those passing the far end of the corridor.
	crossings := map[[2]int]maps.Edge{}
	for _, edge := range graph.Edges {
		crossings[[2]int{edge.From, edge.To}] = edge.Crossing
		crossings[[2]int{edge.To, edge.From}] = edge.Crossing
	}
	for changed := true; changed; {
		changed = false
		for _, edge := range graph.Edges {
			from, fromOk := laneOf[edge.From]
			to, toOk := laneOf[edge.To]
			if fromOk && toOk && from != to && !graph.Nodes[edge.From].Door && !graph.Nodes[edge.To].Door {
				for id, lane := range laneOf {
					if lane == max(from, to) {
						laneOf[id] = min(from, to)
					}
				}
				changed = true
			}
		}
	}

	return &laneMap{graph: graph, laneOf: laneOf, crossings: crossings}
}

// laneCrossing is the part of a route that passes through one or more lanes in a row, with
// nowhere between them for an npc to stand aside.
type laneCrossing struct {
	// inside is true if the route starts in a lane. Otherwise entry is where it enters one.
	inside bool
	entry  math.Vector

	legs []laneLeg
}

// laneLeg is the part of a route that passes through a single lane.
type laneLeg struct {
	lane int

	// enters is false if the route starts in the lane. Otherwise in is where it enters.
	enters bool
	in     math.Vector

	// leaves is false if the route ends in the lane. Otherwise out is where it leaves.
	leaves bool
	out    math.Vector
}

// next returns the first lanes that a route through the navigation graph passes through.
func (m *laneMap) next(route []int) (laneCrossing, bool) {
	for i, id := range route {
		if _, ok := m.laneOf[id]; !ok {
			continue
		}

		crossing := laneCrossing{inside: i == 0}
		if i > 0 {
			crossing.entry = m.crossingPoint(route[i-1], id)
		}

		for j := i; j < len(route); j++ {
			lane, ok := m.laneOf[route[j]]
			if !ok {
				break
			}

			if n := len(crossing.legs); n == 0 || crossing.legs[n-1].lane != lane {
				leg := laneLeg{lane: lane}
				if j > 0 {
					leg.enters = true
					leg.in = m.crossingPoint(route[j-1], route[j])
				}
				crossing.legs = append(crossing.legs, leg)
			}

			if j+1 < len(route) {
				if next, ok := m.laneOf[route[j+1]]; !ok || next != lane {
					leg := &crossing.legs[len(crossing.legs)-1]
					leg.leaves = true
					leg.out = m.crossingPoint(route[j], route[j+1])
				}
			}
		}

		return crossing, true
	}

	return laneCrossing{}, false
}

// crossingPoint returns the middle of the segment along which two adjacent nodes touch.
func (m *laneMap) crossingPoint(from, to int) math.Vector {
	crossing := m.crossings[[2]int{from, to}]
	return crossing.From.Add(crossing.To).Divs(2)
}

// laneHolder is an npc that is in a lane or about to go into it.
type laneHolder struct {
	position math.Vector
	leg      laneLeg
	inside   bool  // false while the npc is still on its way to the lane
	frame    int64 // the last update on which the npc was in or about to go into the lane
}

// laneReservations keeps track of which npcs are using each lane, so that an npc does not go
// into a lane that others are coming through the other way.
type laneReservations struct {
	lanes   *laneMap
	holders map[int]map[entity.Entity]laneHolder
	frame   int64
}

// advance begins a new update. An npc that did not claim a lane during the last one no
// longer holds it.
func (r *laneReservations) advance(base *maps.Base) {
	if r.lanes == nil || r.lanes.graph != base.NavigationGraph {
		r.lanes = newLaneMap(base)
		r.holders = map[int]map[entity.Entity]laneHolder{}
	}

	r.frame++
	for _, holders := range r.holders {
		for npc, holder := range holders {
			if holder.frame < r.frame-1 {
				delete(holders, npc)
			}
		}
	}
}

// holds returns true if an npc claimed a lane on this update or the last.
func (r *laneReservations) holds(npc entity.Entity, lane int) bool {
	_, ok := r.holders[lane][npc]
	return ok
}

// claim records that an npc is in the lanes of a crossing or about to go into them.
func (r *laneReservations) claim(npc entity.Entity, position math.Vector, crossing laneCrossing) {
	for i, leg := range crossing.legs {
		holders, ok := r.holders[leg.lane]
		if !ok {
			holders = map[entity.Entity]laneHolder{}
			r.holders[leg.lane] = holders
		}

		// Remember where an npc that is now inside the lane came in
		if previous, ok := holders[npc]; ok && !leg.enters {
			leg.enters, leg.in = previous.leg.enters, previous.leg.in
		}

		holders[npc] = laneHolder{position: position, leg: leg, inside: crossing.inside && i == 0, frame: r.frame}
	}
}

// retreat returns how far an npc in a lane is from where it came into it. The flag is false
// if the npc does not hold the lane or was in it from the start.
func (r *laneReservations) retreat(npc entity.Entity, lane int, position math.Vector) (float32, bool) {
	holder, ok := r.holders[lane][npc]
	if !ok || !holder.leg.enters {
		return 0, false
	}

	return holder.leg.in.Sub(position).Len(), true
}

func sameLanePoint(a, b math.Vector) bool {
	return a.Sub(b).Len() <= lanePointTolerance
}

// ahead returns the closest npc that is on its way into the first lane of a crossing by the
// same end and has not gone in yet. The flag is false if there is none. Only the holders
// that the given function accepts count.
func (r *laneReservations) ahead(npc entity.Entity, position math.Vector, crossing laneCrossing, counts func(entity.Entity) bool) (entity.Entity, bool) {
	var closest entity.Entity
	closestDistance, found := float32(0), false

	leg := crossing.legs[0]
	for other, holder := range r.holders[leg.lane] {
		if other == npc || holder.inside || !holder.leg.enters || !leg.enters || !sameLanePoint(holder.leg.in, leg.in) || !counts(other) {
			continue
		}

		if distance := holder.position.Sub(position).Len(); !found || distance < closestDistance || (distance == closestDistance && other.ID < closest.ID) {
			closest, closestDistance, found = other, distance, true
		}
	}

	return closest, found
}

// opposing returns the closest npc holding a lane that an npc making the given crossing
// would meet head on. The flag is false if there is none. Only the holders that the given
// function accepts count.
func (r *laneReservations) opposing(npc entity.Entity, position math.Vector, crossing laneCrossing, counts func(entity.Entity) bool) (entity.Entity, bool) {
	same := sameLanePoint

	var closest entity.Entity
	closestDistance, found := float32(0), false

	for _, leg := range crossing.legs {
		for other, holder := range r.holders[leg.lane] {
			if other == npc || !counts(other) {
				continue
			}

			// Two npcs meet if one is leaving where the other comes in, or if they are
			// leaving by different ends
			meets := holder.leg.leaves && leg.enters && same(holder.leg.out, leg.in)
			meets = meets || (holder.leg.enters && leg.leaves && same(leg.out, holder.leg.in))
			meets = meets || (holder.leg.leaves && leg.leaves && !same(holder.leg.out, leg.out))
			if !meets {
				continue
			}

			if distance := holder.position.Sub(position).Len(); !found || distance < closestDistance || (distance == closestDistance && other.ID < closest.ID) {
				closest, closestDistance, found = other, distance, true
			}
		}
	}

	return closest, found
}

// givesWay returns true if an npc with the given behavior stays out of a lane that any other
// npc is coming through the other way. One that does not takes turns only with others like it.
func (b NpcBehavior) givesWay() bool {
	return b == NpcBehaviorReroute || b == NpcBehaviorWait
}

// distanceAlong returns how far along a path the point of it closest to the given point is.
func distanceAlong(path []math.Vector, point math.Vector) float32 {
	best, bestDistance := float32(0), float32(-1)
	traveled := float32(0)

	for i := 1; i < len(path); i++ {
		closest := closestPointOnSegment(point, path[i-1], path[i])
		if distance := closest.Sub(point).Len(); bestDistance < 0 || distance < bestDistance {
			best, bestDistance = traveled+closest.Sub(path[i-1]).Len(), distance
		}

		traveled += path[i].Sub(path[i-1]).Len()
	}

	return best
}

// truncatePath returns the waypoints of the part of a path that is within the given distance
// of its start. The path's first point is where the npc is, and is not a waypoint.
func truncatePath(path []math.Vector, length float32) []math.Vector {
	var waypoints []math.Vector
	for i := 1; i < len(path); i++ {
		leg := path[i].Sub(path[i-1])
		if legLength := leg.Len(); legLength >= length {
			if legLength > 0 {
				return append(waypoints, path[i-1].Add(leg.Muls(length/legLength)))
			}
			break
		} else {
			length -= legLength
		}

		waypoints = append(waypoints, path[i])
	}

	if len(waypoints) == 0 {
		return []math.Vector{path[0]}
	}

	return waypoints
}
