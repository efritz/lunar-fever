package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

func smoothPath(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	// The funnel can emit the same corner more than once, and consecutive segments share
	// the door they meet at. Collapse these so each waypoint appears once.
	var waypoints []math.Vector
	for _, waypoint := range smoothPathsBetweenDoors(navigationGraph, path, startPoint, endPoint) {
		if n := len(waypoints); n == 0 || !waypoints[n-1].Equal(waypoint) {
			waypoints = append(waypoints, waypoint)
		}
	}

	return waypoints
}

// smoothPathsBetweenDoors smooths each run of triangles between doors independently. Each door
// is crossed between two approach points, one on either side, so that the path passes straight
// through the doorway rather than cutting across it at an angle.
func smoothPathsBetweenDoors(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	points := []math.Vector{startPoint}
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
			points = append(points, smoothPathSegment(navigationGraph, path[segmentStart:i], segmentFrom, entry)...)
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
					points = append(points, onAxis)
				}
			}
		}

		points = append(points, exit)
		segmentStart, segmentFrom = i+1, exit
	}

	if segmentStart < len(path) {
		points = append(points, smoothPathSegment(navigationGraph, path[segmentStart:], segmentFrom, endPoint)...)
	} else {
		points = append(points, endPoint)
	}

	return points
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

// smoothPathSegment smooths a run of triangles within a single room.
func smoothPathSegment(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	portals := constructPortals(navigationGraph, path, startPoint, endPoint)
	if len(portals) == 0 {
		return []math.Vector{startPoint, endPoint}
	}

	// Initialize the funnel
	var points []math.Vector
	points = append(points, startPoint)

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
	points = append(points, endPoint)
	return points
}

func constructPortals(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []portal {
	if len(path) == 0 {
		return nil
	}

	// Initialize portals list with start portal
	portals := []portal{{
		Left:  startPoint,
		Right: startPoint,
	}}

	// Find shared edges between consecutive triangles
	for i := 0; i < len(path)-1; i++ {
		currentNode := navigationGraph.Nodes[path[i]]
		nextNode := navigationGraph.Nodes[path[i+1]]

		// Find the shared edge between these nodes
		sharedEdge := findSharedEdge(currentNode.Bound.Vertices, nextNode.Bound.Vertices)
		if sharedEdge == nil {
			continue
		}

		// A portal that the start or end point already lies on does not constrain the path,
		// and a funnel whose apex is collinear with its first portal is degenerate.
		if i == 0 && triarea2(startPoint, sharedEdge[0], sharedEdge[1]) == 0 {
			continue
		}
		if i == len(path)-2 && triarea2(endPoint, sharedEdge[0], sharedEdge[1]) == 0 {
			continue
		}

		// Orient the edge relative to the path direction
		left, right := orientPortalPoints(sharedEdge[0], sharedEdge[1], currentNode.Center, nextNode.Center)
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

// findSharedEdge finds the common edge between two triangles
func findSharedEdge(tri1, tri2 []math.Vector) []math.Vector {
	if len(tri1) != 3 || len(tri2) != 3 {
		panic("findSharedEdge called with non-triangle")
	}

	for i := range 3 {
		for j := range 3 {
			if (tri1[i].Equal(tri2[j]) && tri1[(i+1)%3].Equal(tri2[(j+1)%3])) ||
				(tri1[i].Equal(tri2[(j+1)%3]) && tri1[(i+1)%3].Equal(tri2[j])) {
				return []math.Vector{tri1[i], tri1[(i+1)%3]}
			}
		}
	}
	return nil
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
