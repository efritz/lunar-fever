package navmesh

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

// Mesh answers questions about where on a base a body can walk: where the mesh is, how
// to get from one place on it to another, and how far that is on foot. It depends on
// nothing but the base, so it is the place for anything that is a matter of geometry and
// not of what the npcs on the mesh are up to.
type Mesh struct {
	graph *NavigationGraph

	// neighbors are the nodes next to each node of the graph, by id, which every search needs.
	neighbors [][]neighborInfo

	// triangles are the triangles of the mesh, room by room in the order they were built.
	triangles []Bound

	// doors are the doorways of the base in order of id, as the graph holds them.
	doors []*NavigationNode

	// islands holds, for each node by id, a number that two nodes share if and only if
	// there is a way from one to the other. A search for a way that does not exist looks
	// at every node it can reach before it gives up, and this says so without looking.
	islands []int

	// searcher holds what a search for a way writes down as it goes, kept between
	// searches so that one allocates only the path it returns. It makes planning on a
	// mesh something for one goroutine at a time.
	searcher searcher
}

func NewMesh(base *Base) *Mesh {
	mesh := &Mesh{graph: base.NavigationGraph, neighbors: adjacency(base.NavigationGraph)}
	mesh.islands = islands(mesh.neighbors)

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

	return mesh
}

// Plan returns the waypoints of the shortest path from a position to a target that stays
// clear of the obstructions, along with the nodes of the navigation graph that it passes
// through. The path ends at the point of the navigation mesh closest to the target. The flag
// is false if there is no such path.
func (m *Mesh) Plan(position, target math.Vector, blocked []Obstruction) (waypoints []math.Vector, route []int, _ bool) {
	return m.PlanWhere(position, target, blocked, nil)
}

// PlanWhere is Plan for a body that may not go everywhere. The path passes only through
// nodes of the navigation graph that enter returns true for, apart from the one it starts
// in, which the body has to be let out of. There is no path to a target in a node that the
// body may not enter. A nil enter lets it in everywhere.
func (m *Mesh) PlanWhere(position, target math.Vector, blocked []Obstruction, enter func(node int) bool) (waypoints []math.Vector, route []int, _ bool) {
	var from, to Bound
	minFromDist, minToDist := float32(stdmath.MaxFloat32), float32(stdmath.MaxFloat32)

	for _, bound := range m.triangles {
		if fromDist := bound.DistanceTo(position); fromDist < minFromDist {
			minFromDist = fromDist
			from = bound
		}
		if toDist := bound.DistanceTo(target); toDist < minToDist {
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
		if math.BoundsOf(node.Bound.Vertices...).Contains(position) {
			from = node.Bound
			break
		}
	}

	// The target may be inside a wall's margin or outside of the base entirely. End the
	// path at the closest point the npc can actually stand on.
	destination := to.ClosestPoint(target)

	if m.islands[from.ID] != m.islands[to.ID] || (enter != nil && from.ID != to.ID && !enter(to.ID)) {
		return nil, nil, false
	}

	route = m.searcher.find(m.neighbors, from.ID, to.ID, position, destination, blocked, enter)
	if route == nil {
		return nil, nil, false
	}

	return smoothPath(m.graph, route, position, destination)[1:], route, true
}

// Walk returns how far it is on foot from one point to another, keeping clear of the
// obstructions. The flag is false if there is no way there, or if the mesh does not reach
// all the way to the point.
func (m *Mesh) Walk(from, to math.Vector, blocked []Obstruction) (length float32, _ bool) {
	waypoints, _, ok := m.Plan(from, to, blocked)
	if !ok {
		return 0, false
	}

	end := from
	if len(waypoints) > 0 {
		end = waypoints[len(waypoints)-1]
	}

	return math.PathLength(from, waypoints), end.Sub(to).Len() <= 1
}

// ClosestPoint returns the point of the navigation mesh closest to the given point. The
// flag is false if there is no mesh.
func (m *Mesh) ClosestPoint(point math.Vector) (math.Vector, bool) {
	closest, closestDistance, found := math.Vector{}, float32(0), false
	for _, bound := range m.triangles {
		candidate := bound.ClosestPoint(point)
		if distance := candidate.Sub(point).Len(); !found || distance < closestDistance {
			closest, closestDistance, found = candidate, distance, true
		}
	}

	return closest, found
}

// Within appends the triangles of the navigation mesh within a distance of a point to the
// given slice. A caller that asks on every update passes the slice it got last time, cut to
// no length, to save allocating another.
func (m *Mesh) Within(point math.Vector, distance float32, triangles []Bound) []Bound {
	for _, bound := range m.triangles {
		if bound.DistanceTo(point) <= distance {
			triangles = append(triangles, bound)
		}
	}

	return triangles
}

// OnMesh returns true if a point is on one of the given triangles of the navigation mesh.
func OnMesh(triangles []Bound, point math.Vector) bool {
	for _, bound := range triangles {
		if bound.DistanceTo(point) <= constants.WalkableTolerance {
			return true
		}
	}

	return false
}

const (
	standingRoom              = float32(24)
	minStandingRoomDirections = 3
)

// Roomy returns true if a point is somewhere an npc can stand without being in the way of
// everything that passes: the mesh extends standingRoom from it in at least
// minStandingRoomDirections of eight directions. This rules out one-tile corridors and
// doorways.
func Roomy(triangles []Bound, point math.Vector) bool {
	directions := 0
	for i := range 8 {
		angle := float32(i) * stdmath.Pi / 4
		if OnMesh(triangles, point.Add(math.UnitVector(angle).Muls(standingRoom))) {
			directions++
		}
	}

	return directions >= minStandingRoomDirections
}
