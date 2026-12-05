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

	// triangles are the triangles of the mesh, room by room in the order they were built,
	// and grid finds the ones near a point.
	triangles []Bound
	grid      *triangleGrid

	// doors are the doorways of the base in order of id, as the graph holds them, and
	// doorRects the rectangle each lies in, which Locate and Distance ask of every door.
	doors     []*NavigationNode
	doorRects []math.Rect

	// islands holds, for each node by id, a number that two nodes share if and only if
	// there is a way from one to the other. A search for a way that does not exist looks
	// at every node it can reach before it gives up, and this says so without looking.
	islands []int

	// searcher holds what a search for a way writes down as it goes, kept between
	// searches so that one allocates only the path it returns. It and the grid make
	// asking anything of a mesh something for one goroutine at a time.
	searcher searcher

	// smoother holds what straightening a path writes down, in the same way.
	smoother smoother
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

	mesh.grid = newTriangleGrid(mesh.triangles)

	for _, node := range base.NavigationGraph.Nodes {
		if node.Door {
			mesh.doors = append(mesh.doors, node)
			mesh.doorRects = append(mesh.doorRects, math.BoundsOf(node.Bound.Vertices...))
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
	from, ok := m.Locate(position)
	if !ok {
		return nil, nil, false
	}

	to, destination, ok := m.End(target)
	if !ok {
		return nil, nil, false
	}

	if m.islands[from] != m.islands[to] || (enter != nil && from != to && !enter(to)) {
		return nil, nil, false
	}

	route = m.searcher.find(m.neighbors, from, to, position, destination, blocked, enter)
	if route == nil {
		return nil, nil, false
	}

	return m.Follow(route, position, destination), route, true
}

// Locate returns the node of the navigation graph that a path from a position starts in:
// that of the triangle nearest it, and of two as near the one that comes first. The flag is
// false if there is no mesh.
func (m *Mesh) Locate(position math.Vector) (node int, _ bool) {
	nearest, _ := m.grid.nearest(position, false)
	if nearest < 0 {
		return 0, false
	}

	// While standing in a doorway the npc is between two rooms. Start from the door itself
	// so that the path continues out the far side instead of turning back to approach it.
	for i, rect := range m.doorRects {
		if rect.Contains(position) {
			return m.doors[i].Bound.ID, true
		}
	}

	return m.triangles[nearest].ID, true
}

// End returns where a path to a target ends: the node of the navigation graph, and the
// point in it. The target may be inside a wall's margin or outside of the base entirely,
// so the path ends at the closest point the npc can actually stand on. The flag is false if
// there is no mesh.
func (m *Mesh) End(target math.Vector) (node int, point math.Vector, _ bool) {
	nearest, _ := m.grid.nearest(target, false)
	if nearest < 0 {
		return 0, math.Vector{}, false
	}

	return m.triangles[nearest].ID, m.triangles[nearest].ClosestPoint(target), true
}

// Follow returns the waypoints of the shortest path from a position through the given
// nodes of the navigation graph, in order, to a point in the last of them. The position
// is in the first. It is the last step of a plan, and all of one for a body that is still
// among the nodes it planned its way through.
func (m *Mesh) Follow(route []int, position, end math.Vector) []math.Vector {
	return m.FollowInto(nil, route, position, end)
}

// FollowInto is Follow that puts the waypoints in the given slice, over whatever it held,
// so that a body that asks on every update allocates only when its way grows longer than
// any it has had.
func (m *Mesh) FollowInto(waypoints []math.Vector, route []int, position, end math.Vector) []math.Vector {
	return m.smoother.smooth(waypoints[:0], m.graph, m.neighbors, route, position, end)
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
	nearest, _ := m.grid.nearest(point, true)
	if nearest < 0 {
		return math.Vector{}, false
	}

	return m.triangles[nearest].ClosestPoint(point), true
}

// Distance returns how far a point is from the nearest node of the navigation graph, which
// is zero for a point on a triangle of the mesh or in a doorway, and -1 if there is neither.
// It is what measuring the distance to every node gives, without measuring the triangles
// that the grid files far from the point.
func (m *Mesh) Distance(point math.Vector) float32 {
	distance := float32(-1)
	if nearest, d := m.grid.nearest(point, false); nearest >= 0 {
		distance = d
	}

	for _, rect := range m.doorRects {
		// A doorway is a rectangle that lies along the axes.
		if d := rect.DistanceTo(point); distance < 0 || d < distance {
			distance = d
		}
	}

	return distance
}

// Within appends the triangles of the navigation mesh within a distance of a point to the
// given slice. A caller that asks on every update passes the slice it got last time, cut to
// no length, to save allocating another.
func (m *Mesh) Within(point math.Vector, distance float32, triangles []Bound) []Bound {
	return m.grid.within(point, distance, triangles)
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
