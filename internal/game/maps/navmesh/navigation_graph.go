package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

type NavigationGraph struct {
	// Nodes are the triangles of the mesh, room by room in the order they were built, and
	// then its doorways. The id of a node is its index here, which is also the ID of its
	// bound, so ranging over the nodes visits them in the same order on every run.
	Nodes     []*NavigationNode
	Edges     []*NavigationEdge
	Obstacles []Edge
}

type NavigationNode struct {
	Door   bool
	Bound  Bound
	Center math.Vector
}

func newNavigationNode(bound Bound, door bool) *NavigationNode {
	return &NavigationNode{
		Door:   door,
		Bound:  bound,
		Center: math.Centroid(bound.Vertices),
	}
}

type NavigationEdge struct {
	From int
	To   int

	// Crossing is the segment along which the two nodes touch. A path from one node to the
	// other passes through some point of it. For a door this is the single point directly
	// in front of the doorway.
	Crossing Edge
}

// constructNavigationGraph returns a graph where each node is a unique bound and each edge
// denotes two bounds that share an edge without an obstacle between them.
// The bounds of the rooms are numbered from zero in the order they are held. Each door
// becomes a node of its own, numbered after them.
func constructNavigationGraph(rooms []Room, walls []Edge, doors []Edge) *NavigationGraph {
	var nodes []*NavigationNode
	for _, room := range rooms {
		for _, bound := range room.Bounds {
			nodes = append(nodes, newNavigationNode(bound, false))
		}
	}

	var doorBounds []Bound
	for _, door := range doors {
		bound := expandDoorEdge(door)
		bound.ID = len(nodes)
		doorBounds = append(doorBounds, bound)
		nodes = append(nodes, newNavigationNode(bound, true))
	}

	return &NavigationGraph{
		Nodes: nodes,
		Edges: append(
			findAdjacentBoundsWithinSameRoom(rooms, newEdgeIndex(walls)),
			findAjacentBoundsConnectedByDoor(rooms, doorBounds)...,
		),
		Obstacles: walls,
	}
}

func findAdjacentBoundsWithinSameRoom(rooms []Room, walls *edgeIndex) []*NavigationEdge {
	var edges []*NavigationEdge
	for _, room := range rooms {
		// Two bounds share an edge only if the boxes around them touch, which nearly every
		// pair of a large room does not
		boxes := make([]box, len(room.Bounds))
		for i, bound := range room.Bounds {
			boxes[i] = boxAround(bound.Vertices)
		}

		for i := 0; i < len(room.Bounds); i++ {
			for j := i + 1; j < len(room.Bounds); j++ {
				if !boxes[i].touches(boxes[j]) {
					continue
				}

				b1 := room.Bounds[i]
				b2 := room.Bounds[j]

				if crossing, ok := sharedFreeEdgeAround(b1, b2, walls); ok {
					edges = append(edges, &NavigationEdge{
						From:     b1.ID,
						To:       b2.ID,
						Crossing: crossing,
					})
				}
			}
		}
	}

	return edges
}

// sharedFreeEdge returns the edge that two bounds have in common, provided no wall lies along it.
func sharedFreeEdge(a, b Bound, walls []Edge) (Edge, bool) {
	return sharedFreeEdgeAround(a, b, newEdgeIndex(walls))
}

// sharedFreeEdgeAround is sharedFreeEdge with the walls already indexed.
func sharedFreeEdgeAround(a, b Bound, walls *edgeIndex) (Edge, bool) {
	n := len(a.Vertices)
	m := len(b.Vertices)

	for i := 0; i < len(a.Vertices); i++ {
		v1 := a.Vertices[i]
		v2 := a.Vertices[nextVertexIndex(i, n)]

		for j := 0; j < len(b.Vertices); j++ {
			v3 := b.Vertices[j]
			v4 := b.Vertices[nextVertexIndex(j, m)]

			if (v1.Equal(v3) && v2.Equal(v4)) || (v1.Equal(v4) && v2.Equal(v3)) {
				if walls.overlaps(v1, v2) {
					return Edge{}, false
				}

				return Edge{From: v1, To: v2}, true
			}
		}
	}

	return Edge{}, false
}

// DoorApproachPoint returns the point directly in front of a doorway on the side of the given
// neighboring bound: the middle of the door edge that the neighbor lies along. The flag is false
// if no edge of the neighbor passes in front of the middle of the doorway.
//
// The edges need not be equal. A door bound spans the full width of its doorway, but the
// navigable area on either side may be narrower than that (such as a single-tile corridor
// shrunk by its walls), or may only brush the doorway to one side of its middle.
func DoorApproachPoint(door, neighbor Bound) (math.Vector, bool) {
	n := len(door.Vertices)
	m := len(neighbor.Vertices)

	for i, d1 := range door.Vertices {
		d2 := door.Vertices[nextVertexIndex(i, n)]
		middle := d1.Add(d2).Divs(2)

		for j, v1 := range neighbor.Vertices {
			v2 := neighbor.Vertices[nextVertexIndex(j, m)]

			if d1.X == d2.X && v1.X == v2.X && v1.X == d1.X && v1.Y != v2.Y {
				if min(v1.Y, v2.Y) <= middle.Y && middle.Y <= max(v1.Y, v2.Y) {
					return middle, true
				}
			}

			if d1.Y == d2.Y && v1.Y == v2.Y && v1.Y == d1.Y && v1.X != v2.X {
				if min(v1.X, v2.X) <= middle.X && middle.X <= max(v1.X, v2.X) {
					return middle, true
				}
			}
		}
	}

	return math.Vector{}, false
}

func findAjacentBoundsConnectedByDoor(rooms []Room, doorBounds []Bound) []*NavigationEdge {
	var edges []*NavigationEdge
	for _, doorBound := range doorBounds {
		for _, room := range rooms {
			for _, bound := range room.Bounds {
				if point, ok := DoorApproachPoint(doorBound, bound); ok {
					edges = append(edges, &NavigationEdge{
						From:     doorBound.ID,
						To:       bound.ID,
						Crossing: Edge{From: point, To: point},
					})
				}
			}
		}
	}

	return edges
}
