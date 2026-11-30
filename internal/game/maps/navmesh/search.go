package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

type nodeInfo struct {
	id     int
	parent int         // Parent node in the path
	point  math.Vector // Where the path enters this node
	g      float32     // Length of the path from the start to that point
	h      float32     // Heuristic estimate from that point to the goal
}

type neighborInfo struct {
	id       int
	crossing Edge
}

// adjacency returns the nodes next to each node of a navigation graph, by id and in the
// order of the graph's edges, with the segment along which each pair touches. A mesh works
// it out once.
func adjacency(navigationGraph *NavigationGraph) [][]neighborInfo {
	neighbors := make([][]neighborInfo, len(navigationGraph.Nodes))
	for _, edge := range navigationGraph.Edges {
		neighbors[edge.From] = append(neighbors[edge.From], neighborInfo{id: edge.To, crossing: edge.Crossing})
		neighbors[edge.To] = append(neighbors[edge.To], neighborInfo{id: edge.From, crossing: edge.Crossing})
	}

	return neighbors
}

// islands numbers the parts of a graph that have no way between them, and returns the number
// of the part that each node is in.
func islands(neighbors [][]neighborInfo) []int {
	numbers := make([]int, len(neighbors))
	for i := range numbers {
		numbers[i] = -1
	}

	var queue []int
	for start := range neighbors {
		if numbers[start] >= 0 {
			continue
		}

		numbers[start] = start
		queue = append(queue[:0], start)

		for head := 0; head < len(queue); head++ {
			for _, neighbor := range neighbors[queue[head]] {
				if numbers[neighbor.id] < 0 {
					numbers[neighbor.id] = start
					queue = append(queue, neighbor.id)
				}
			}
		}
	}

	return numbers
}

// search finds a sequence of adjacent nodes leading from the node containing startPoint to the
// node containing goalPoint.
//
// Costs are measured along the path itself: from the point where it enters one node to the
// point where it crosses into the next. Triangles of the mesh are often long slivers whose
// centers are far from where a path would actually cross them, so distances between centers
// are a poor estimate of the distance traveled.
//
// The path stays clear of the obstructions, and of the nodes that enter returns false for,
// if it is given. No path is returned if that leaves no way to the goal.
func search(neighbors [][]neighborInfo, from, to int, startPoint, goalPoint math.Vector, blocked []Obstruction, enter func(node int) bool) []int {
	openSet := map[int]*nodeInfo{}
	closedSet := map[int]any{}
	allNodes := map[int]*nodeInfo{}

	// Initialize open set with start node
	startNode := &nodeInfo{id: from, parent: -1, point: startPoint, g: 0, h: goalPoint.Sub(startPoint).Len()}
	openSet[from] = startNode
	allNodes[from] = startNode

	for len(openSet) > 0 {
		// Find lowest cost node in open set
		// Nodes of equal cost are taken in order of id. The open set is a map, and without
		// this the choice between them, and so the path, would vary from run to run.
		var current *nodeInfo
		var currentID int
		var currentCost float32
		for id, node := range openSet { //nolint:simulation_determinism // picks the cheapest, and the lower id of two equally cheap
			cost := node.g + node.h
			if current == nil || cost < currentCost || (cost == currentCost && id < currentID) {
				current, currentID, currentCost = node, id, cost
			}
		}

		if currentID == to && !legBlocked(current.point, goalPoint, blocked) {
			// Found goal, reconstruct path
			return reconstructPath(current, allNodes)
		}

		// Move from open set to closed set
		delete(openSet, currentID)
		closedSet[currentID] = struct{}{}

		// Expand neighbors
		for _, neighborInfo := range neighbors[currentID] {
			neighborID := neighborInfo.id
			if _, ok := closedSet[neighborID]; ok {
				continue
			}
			if enter != nil && !enter(neighborID) {
				continue
			}

			point, ok := clearCrossingPoint(current.point, goalPoint, neighborInfo.crossing, blocked)
			if !ok {
				continue
			}

			tentativeG := current.g + point.Sub(current.point).Len()

			neighbor, exists := openSet[neighborID]
			if !exists {
				// Discovered neighbor for first time
				neighbor = &nodeInfo{id: neighborID, parent: currentID, point: point, g: tentativeG, h: goalPoint.Sub(point).Len()}
				openSet[neighborID] = neighbor
				allNodes[neighborID] = neighbor
			} else if tentativeG+goalPoint.Sub(point).Len() < neighbor.g+neighbor.h {
				// Discovered better path for existing neighbor
				neighbor.g = tentativeG
				neighbor.h = goalPoint.Sub(point).Len()
				neighbor.point = point
				neighbor.parent = currentID
			}
		}
	}

	// No path exists
	return nil
}

// clearCrossingPoint returns the point at which to cross the given segment on the way from
// one point to another. This is the point that makes the path shortest, unless walking to
// it would bring an npc within reach of a blocked spot. In that case it is the best of a
// few points spread along the segment that can be walked to, if there are any.
func clearCrossingPoint(from, to math.Vector, crossing Edge, blocked []Obstruction) (math.Vector, bool) {
	point := crossingPoint(from, to, crossing)
	if !legBlocked(from, point, blocked) {
		return point, true
	}

	best, bestLength, found := math.Vector{}, float32(0), false
	span := crossing.To.Sub(crossing.From)

	for i := 0; i <= clearCrossingSamples; i++ {
		candidate := crossing.From.Add(span.Muls(float32(i) / clearCrossingSamples))
		if legBlocked(from, candidate, blocked) {
			continue
		}

		if length := candidate.Sub(from).Len() + to.Sub(candidate).Len(); !found || length < bestLength {
			best, bestLength, found = candidate, length, true
		}
	}

	return best, found
}

// clearCrossingSamples is the number of intervals a crossing is divided into when looking
// for a point on it that can be walked to.
const clearCrossingSamples = 8

// crossingPoint returns the point on the given segment that a path from one point to another
// would pass through if it were as short as possible.
func crossingPoint(from, to math.Vector, crossing Edge) math.Vector {
	if crossing.From.Equal(crossing.To) {
		return crossing.From
	}

	span := crossing.To.Sub(crossing.From)
	length := func(t float32) float32 {
		point := crossing.From.Add(span.Muls(t))
		return point.Sub(from).Len() + to.Sub(point).Len()
	}

	// The length of the path is convex in the position along the segment
	lo, hi := float32(0), float32(1)
	for range 24 {
		t1 := lo + (hi-lo)/3
		t2 := hi - (hi-lo)/3

		if length(t1) < length(t2) {
			hi = t2
		} else {
			lo = t1
		}
	}

	return crossing.From.Add(span.Muls((lo + hi) / 2))
}

func reconstructPath(goal *nodeInfo, nodes map[int]*nodeInfo) []int {
	path := []int{goal.id}
	for current := goal; current.parent != -1; current = nodes[current.parent] {
		path = append([]int{current.parent}, path...)
	}

	return path
}

//
//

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
