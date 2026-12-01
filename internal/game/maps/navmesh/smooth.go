package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

// smoother holds what straightening a path writes down as it goes, kept between one path and
// the next so that straightening one allocates only the waypoints it returns, and nothing
// when it is handed somewhere to put them.
type smoother struct {
	// points are the points of the path before the ones that repeat are taken out.
	points []math.Vector

	// portals are the edges that the run of triangles being straightened crosses.
	portals []portal
}

// smoothPath returns the points of the shortest path through the given nodes, from the start
// point to the end point, with both.
func smoothPath(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	var s smoother
	return s.smooth([]math.Vector{startPoint}, navigationGraph, path, startPoint, endPoint)
}

// smooth appends the points of the shortest path through the given nodes that come after
// the start point to the given waypoints, down to the end point.
func (s *smoother) smooth(waypoints []math.Vector, navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	s.points = s.points[:0]
	s.smoothPathsBetweenDoors(navigationGraph, path, startPoint, endPoint)

	// The funnel can emit the same corner more than once, and consecutive segments share
	// the door they meet at. Collapse these so each waypoint appears once. The first of
	// the points is the start, which is where the body already is.
	last := startPoint
	for _, waypoint := range s.points[1:] {
		if !last.Equal(waypoint) {
			waypoints = append(waypoints, waypoint)
			last = waypoint
		}
	}

	return waypoints
}

// smoothPathsBetweenDoors smooths each run of triangles between doors independently. Each door
// is crossed between two approach points, one on either side, so that the path passes straight
// through the doorway rather than cutting across it at an angle.
func (s *smoother) smoothPathsBetweenDoors(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) {
	s.points = append(s.points, startPoint)
	segmentStart := 0
	segmentFrom := startPoint

	for i, id := range path {
		node := navigationGraph.Nodes[id]
		if !node.Door {
			continue
		}

		// Smooth the run of triangles leading up to the near side of the door. If the path
		// begins inside the doorway there is nothing to approach.
		if i > segmentStart {
			entry := doorApproachPoint(node, navigationGraph.Nodes[path[i-1]])
			s.smoothPathSegment(navigationGraph, path[segmentStart:i], segmentFrom, entry)
		}

		exit := node.Center
		if i+1 < len(path) {
			exit = doorApproachPoint(node, navigationGraph.Nodes[path[i+1]])
		}

		// A path that begins inside the doorway but off to one side would clip the door frame
		// on its way out. Move onto the line through the middle of the doorway first.
		if i == 0 {
			if axis := exit.Sub(node.Center).Normalize(); axis.Len() > 0 {
				onAxis := node.Center.Add(axis.Muls(startPoint.Sub(node.Center).Dot(axis)))
				if onAxis.Sub(startPoint).Len() > doorAxisTolerance {
					s.points = append(s.points, onAxis)
				}
			}
		}

		s.points = append(s.points, exit)
		segmentStart, segmentFrom = i+1, exit
	}

	if segmentStart < len(path) {
		s.smoothPathSegment(navigationGraph, path[segmentStart:], segmentFrom, endPoint)
	} else {
		s.points = append(s.points, endPoint)
	}
}

// doorAxisTolerance is how far to one side of a doorway's middle a path may begin before it
// is first brought back to the middle.
const doorAxisTolerance = float32(2)

// doorApproachPoint returns the point directly in front of a doorway on the side of the given
// neighboring node. This point lies on the boundary of the neighbor.
func doorApproachPoint(door, neighbor *NavigationNode) math.Vector {
	if point, ok := DoorApproachPoint(door.Bound, neighbor.Bound); ok {
		return point
	}

	return door.Center
}

// smoothPathSegment smooths a run of triangles within a single room, and adds its points to
// the ones gathered, from the start point of the run to its end point.
func (s *smoother) smoothPathSegment(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) {
	s.portals = appendPortals(s.portals[:0], navigationGraph, path, startPoint, endPoint)
	portals := s.portals

	// Initialize the funnel
	points := append(s.points, startPoint)
	if len(portals) == 0 {
		s.points = append(points, endPoint)
		return
	}

	// Initialize funnel state
	apex := startPoint
	left := startPoint
	right := startPoint
	apexIndex := 0
	leftIndex := 0
	rightIndex := 0

	// Process each portal
	for i := 1; i < len(portals); i++ {
		portalLeft := portals[i].Left
		portalRight := portals[i].Right

		// Update right vertex
		if triarea2(apex, right, portalRight) <= 0 {
			if apex.Equal(right) || triarea2(apex, left, portalRight) > 0 {
				// Tighten the funnel
				right = portalRight
				rightIndex = i
			} else {
				// Right over left, insert left to path and restart scan from portal left point
				points = append(points, left)
				apex = left
				apexIndex = leftIndex
				left = apex
				right = apex
				leftIndex = apexIndex
				rightIndex = apexIndex
				i = apexIndex
				continue
			}
		}

		// Update left vertex
		if triarea2(apex, left, portalLeft) >= 0 {
			if apex.Equal(left) || triarea2(apex, right, portalLeft) < 0 {
				// Tighten the funnel
				left = portalLeft
				leftIndex = i
			} else {
				// Left over right, insert right to path and restart scan from portal right point
				points = append(points, right)
				apex = right
				apexIndex = rightIndex
				left = apex
				right = apex
				leftIndex = apexIndex
				rightIndex = apexIndex
				i = apexIndex
				continue
			}
		}
	}

	// Add the end point
	s.points = append(points, endPoint)
}

// constructPortals returns the edges that a path through the given triangles crosses, with
// the start point before them and the end point after, each as an edge of no length.
func constructPortals(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []portal {
	return appendPortals(nil, navigationGraph, path, startPoint, endPoint)
}

// appendPortals is constructPortals into the given slice.
func appendPortals(portals []portal, navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []portal {
	if len(path) == 0 {
		return portals
	}

	// Initialize portals list with start portal
	portals = append(portals, portal{
		Left:  startPoint,
		Right: startPoint,
	})

	// Find shared edges between consecutive triangles
	for i := 0; i < len(path)-1; i++ {
		currentNode := navigationGraph.Nodes[path[i]]
		nextNode := navigationGraph.Nodes[path[i+1]]

		// Find the shared edge between these nodes
		from, to, ok := findSharedEdge(currentNode.Bound.Vertices, nextNode.Bound.Vertices)
		if !ok {
			continue
		}

		// A portal that the start or end point already lies on does not constrain the path,
		// and a funnel whose apex is collinear with its first portal is degenerate.
		if i == 0 && triarea2(startPoint, from, to) == 0 {
			continue
		}
		if i == len(path)-2 && triarea2(endPoint, from, to) == 0 {
			continue
		}

		// Orient the edge relative to the path direction
		left, right := orientPortalPoints(from, to, currentNode.Center, nextNode.Center)
		portals = append(portals, portal{
			Left:  left,
			Right: right,
		})
	}

	// Add end portal
	portals = append(portals, portal{
		Left:  endPoint,
		Right: endPoint,
	})

	return portals
}

// findSharedEdge finds the common edge between two triangles. The flag is false if they
// have none.
func findSharedEdge(tri1, tri2 []math.Vector) (from, to math.Vector, _ bool) {
	if len(tri1) != 3 || len(tri2) != 3 {
		panic("findSharedEdge called with non-triangle")
	}

	for i := range 3 {
		for j := range 3 {
			if (tri1[i].Equal(tri2[j]) && tri1[(i+1)%3].Equal(tri2[(j+1)%3])) ||
				(tri1[i].Equal(tri2[(j+1)%3]) && tri1[(i+1)%3].Equal(tri2[j])) {
				return tri1[i], tri1[(i+1)%3], true
			}
		}
	}

	return math.Vector{}, math.Vector{}, false
}

// orientPortalPoints ensures the portal points are oriented correctly relative to the path direction
func orientPortalPoints(p1, p2, from, to math.Vector) (left, right math.Vector) {
	// Use the cross product to determine which point should be left/right
	path := to.Sub(from)
	edge := p2.Sub(p1)
	cross := path.X*edge.Y - path.Y*edge.X

	if cross < 0 {
		return p1, p2
	}
	return p2, p1
}

// triarea2 returns twice the signed area of the triangle abc
// positive if ccw, negative if cw, 0 if collinear
func triarea2(a, b, c math.Vector) float32 {
	return (c.X-a.X)*(b.Y-a.Y) - (b.X-a.X)*(c.Y-a.Y)
}

type portal struct {
	Left  math.Vector
	Right math.Vector
}
