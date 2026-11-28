package world

import (
	stdmath "math"
	"sort"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// walkableTolerance is how far outside the navigation mesh a point may be and still count as
// on it.
const walkableTolerance = float32(0.5)

// navMesh answers questions about where on a base a body can walk: where the mesh is, how
// to get from one place on it to another, and how far that is on foot. It depends on
// nothing but the base, so it is the place for anything that is a matter of geometry and
// not of what the npcs on the mesh are up to.
type navMesh struct {
	graph *maps.NavigationGraph

	// triangles are the triangles of the mesh, room by room in the order they were built.
	triangles []maps.Bound

	// doors are the doorways of the base in order of id.
	doors []*maps.NavigationNode
}

func newNavMesh(base *maps.Base) *navMesh {
	mesh := &navMesh{graph: base.NavigationGraph}

	for _, room := range base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) == 3 {
				mesh.triangles = append(mesh.triangles, bound)
			}
		}
	}

	for _, node := range base.NavigationGraph.Nodes {
		if node.Door {
			mesh.doors = append(mesh.doors, node)
		}
	}
	sort.Slice(mesh.doors, func(i, j int) bool { return mesh.doors[i].Bound.ID < mesh.doors[j].Bound.ID })

	return mesh
}

// plan returns the waypoints of the shortest path from a position to a target that stays
// clear of the blocked spots, along with the nodes of the navigation graph that it passes
// through. The path ends at the point of the navigation mesh closest to the target. The flag
// is false if there is no such path.
func (m *navMesh) plan(position, target math.Vector, blocked []blockedSpot) (waypoints []math.Vector, route []int, _ bool) {
	var from, to maps.Bound
	minFromDist, minToDist := float32(stdmath.MaxFloat32), float32(stdmath.MaxFloat32)

	for _, bound := range m.triangles {
		if fromDist := pointToTriangleDistance(position, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]); fromDist < minFromDist {
			minFromDist = fromDist
			from = bound
		}
		if toDist := pointToTriangleDistance(target, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]); toDist < minToDist {
			minToDist = toDist
			to = bound
		}
	}
	if len(from.Vertices) != 3 || len(to.Vertices) != 3 {
		return nil, nil, false
	}

	// While standing in a doorway the npc is between two rooms. Start from the door itself
	// so that the path continues out the far side instead of turning back to approach it.
	for _, node := range m.doors {
		if pointInAxisAlignedBound(position, node.Bound.Vertices) {
			from = node.Bound
			break
		}
	}

	// The target may be inside a wall's margin or outside of the base entirely. End the
	// path at the closest point the npc can actually stand on.
	destination := closestPointOnTriangle(target, to.Vertices[0], to.Vertices[1], to.Vertices[2])

	route = search(m.graph, from.ID, to.ID, position, destination, blocked)
	if route == nil {
		return nil, nil, false
	}

	return smoothPath(m.graph, route, position, destination)[1:], route, true
}

// walk returns how far it is on foot from one point to another, keeping clear of the
// blocked spots. The flag is false if there is no way there, or if the mesh does not reach
// all the way to the point.
func (m *navMesh) walk(from, to math.Vector, blocked []blockedSpot) (length float32, _ bool) {
	waypoints, _, ok := m.plan(from, to, blocked)
	if !ok {
		return 0, false
	}

	for _, waypoint := range waypoints {
		length += waypoint.Sub(from).Len()
		from = waypoint
	}

	return length, from.Sub(to).Len() <= 1
}

// closestPoint returns the point of the navigation mesh closest to the given point. The
// flag is false if there is no mesh.
func (m *navMesh) closestPoint(point math.Vector) (math.Vector, bool) {
	closest, closestDistance, found := math.Vector{}, float32(0), false
	for _, bound := range m.triangles {
		candidate := closestPointOnTriangle(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2])
		if distance := candidate.Sub(point).Len(); !found || distance < closestDistance {
			closest, closestDistance, found = candidate, distance, true
		}
	}

	return closest, found
}

// within appends the triangles of the navigation mesh within a distance of a point to the
// given slice. A caller that asks on every update passes the slice it got last time, cut to
// no length, to save allocating another.
func (m *navMesh) within(point math.Vector, distance float32, triangles []maps.Bound) []maps.Bound {
	for _, bound := range m.triangles {
		if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= distance {
			triangles = append(triangles, bound)
		}
	}

	return triangles
}

// onMesh returns true if a point is on one of the given triangles of the navigation mesh.
func onMesh(triangles []maps.Bound, point math.Vector) bool {
	for _, bound := range triangles {
		if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= walkableTolerance {
			return true
		}
	}

	return false
}

const (
	standingRoom              = float32(24)
	minStandingRoomDirections = 3
)

// roomy returns true if a point is somewhere an npc can stand without being in the way of
// everything that passes: the mesh extends standingRoom from it in at least
// minStandingRoomDirections of eight directions. This rules out one-tile corridors and
// doorways.
func roomy(triangles []maps.Bound, point math.Vector) bool {
	directions := 0
	for i := 0; i < 8; i++ {
		angle := float32(i) * stdmath.Pi / 4
		if onMesh(triangles, point.Add(math.Vector{X: math.Cos32(angle), Y: math.Sin32(angle)}.Muls(standingRoom))) {
			directions++
		}
	}

	return directions >= minStandingRoomDirections
}
