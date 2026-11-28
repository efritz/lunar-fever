package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

type PathfindingComponent struct {
	// NextWaypoint []math.Vector
	Target    *math.Vector
	Waypoints []math.Vector
	Behavior  NpcBehavior

	// Patience is how long in milliseconds the npc stays stopped by another body before it
	// counts as blocked. Zero means DefaultNpcPatienceMs.
	Patience int64

	// BlockedMs is how long the npc has been stopped by the body BlockedBy, which is only
	// meaningful while BlockedMs is positive. These are kept up to date for every npc that
	// stops for other bodies, so that whatever chooses its behavior can react to them.
	//
	// A shove npc does not stop for a body, so for one these say which body it is pushing
	// against while it is making less than half its speed.
	BlockedMs int64
	BlockedBy entity.Entity

	// StuckMs is how long an npc with a target has gone without getting anywhere, whatever
	// the reason: stopped by a body, waiting its turn for a lane, or pushing against something
	// that will not move. It is zero for an npc with no target.
	StuckMs int64

	// stuckAnchor is where the npc was when StuckMs was last zero.
	stuckAnchor math.Vector

	// destination is where the npc is walking to in order to reach Target: the target itself,
	// or a place near it if the target is taken. destinationTarget is the target that it was
	// chosen for, and destinationCooldownMs how long until the npc checks it again.
	destination           *math.Vector
	destinationTarget     math.Vector
	destinationCooldownMs int64

	// laneRetreat is how far the npc is from where it came into the lane that it is in, or
	// negative if it is not in a lane.
	laneRetreat float32

	// blockedSpots are the places where the npc found a body blocking its way. Its path
	// stays clear of them for as long as it can.
	blockedSpots []blockedSpot

	// stepAside is where an npc with no target is walking to in order to get out of the way
	// of another npc, and stepAsideCooldownMs how long until it may choose such a place again.
	stepAside           *math.Vector
	stepAsideCooldownMs int64

	// stepAsideForLane is true if the npc is stepping aside for one that it met at or in a
	// lane on the way to its target. It goes on to its target afterward.
	stepAsideForLane bool
}

type blockedSpot struct {
	position    math.Vector
	reach       float32 // how close to the spot a path may come
	remainingMs int64   // how much longer the spot is avoided once nothing is standing there
}

// DefaultNpcPatienceMs is how long an npc stays stopped by another body before it counts as
// blocked, unless it has a patience of its own.
const DefaultNpcPatienceMs = int64(1500)

// Blocked returns true if the npc has been stopped by another body for longer than its patience.
func (c *PathfindingComponent) Blocked() bool {
	return c.BlockedMs >= c.patience()
}

// Stuck returns true if the npc has gone without getting anywhere for longer than its patience.
func (c *PathfindingComponent) Stuck() bool {
	return c.StuckMs >= c.patience()
}

func (c *PathfindingComponent) patience() int64 {
	if c.Patience > 0 {
		return c.Patience
	}

	return DefaultNpcPatienceMs
}

// BlockedSpots returns the places where the npc found a body blocking its way and is avoiding.
func (c *PathfindingComponent) BlockedSpots() []math.Vector {
	spots := make([]math.Vector, 0, len(c.blockedSpots))
	for _, spot := range c.blockedSpots {
		spots = append(spots, spot.position)
	}

	return spots
}

type PathfindingComponentType struct{}

var pathfindingComponentType = PathfindingComponentType{}

func (c *PathfindingComponent) ComponentType() PathfindingComponentType {
	return pathfindingComponentType
}

//
//
//

type nodeInfo struct {
	id     int
	parent int         // Parent node in the path
	point  math.Vector // Where the path enters this node
	g      float32     // Length of the path from the start to that point
	h      float32     // Heuristic estimate from that point to the goal
}

type neighborInfo struct {
	id       int
	crossing maps.Edge
}

// search finds a sequence of adjacent nodes leading from the node containing startPoint to the
// node containing goalPoint.
//
// Costs are measured along the path itself: from the point where it enters one node to the
// point where it crosses into the next. Triangles of the mesh are often long slivers whose
// centers are far from where a path would actually cross them, so distances between centers
// are a poor estimate of the distance traveled.
//
// The path stays clear of the blocked spots. No path is returned if that leaves no way to
// the goal.
func search(navigationGraph *maps.NavigationGraph, from, to int, startPoint, goalPoint math.Vector, blocked []blockedSpot) []int {
	neighbors := map[int][]neighborInfo{}
	for _, edge := range navigationGraph.Edges {
		neighbors[edge.From] = append(neighbors[edge.From], neighborInfo{id: edge.To, crossing: edge.Crossing})
		neighbors[edge.To] = append(neighbors[edge.To], neighborInfo{id: edge.From, crossing: edge.Crossing})
	}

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
		for id, node := range openSet {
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

const (
	// blockedSpotReach is how close to a blocked spot a path may come at first. A body
	// standing at the spot would be in the way of an npc passing any closer.
	blockedSpotReach = avoidanceRadius + 8

	// A path that passes just outside the reach of a spot may still be one that an npc
	// cannot follow, since it also has to keep off the walls. Each time an npc is blocked at
	// the same spot again, the spot's reach grows by blockedSpotReachStep up to
	// maxBlockedSpotReach.
	blockedSpotReachStep = float32(32)
	maxBlockedSpotReach  = float32(192)
)

// legBlocked returns true if walking in a straight line from one point to another would
// bring an npc within reach of a blocked spot. A leg that starts within reach of a spot and
// only gets further from it is not blocked, as otherwise an npc standing near one could not
// leave.
func legBlocked(from, to math.Vector, blocked []blockedSpot) bool {
	if from.Equal(to) {
		return false
	}

	for _, spot := range blocked {
		closest := closestPointOnSegment(spot.position, from, to)
		if !closest.Equal(from) && spot.position.Sub(closest).Len() <= spot.reach {
			return true
		}
	}

	return false
}

// clearCrossingPoint returns the point at which to cross the given segment on the way from
// one point to another. This is the point that makes the path shortest, unless walking to
// it would bring an npc within reach of a blocked spot. In that case it is the best of a
// few points spread along the segment that can be walked to, if there are any.
func clearCrossingPoint(from, to math.Vector, crossing maps.Edge, blocked []blockedSpot) (math.Vector, bool) {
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
func crossingPoint(from, to math.Vector, crossing maps.Edge) math.Vector {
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
	for i := 0; i < 24; i++ {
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

func smoothPath(navigationGraph *maps.NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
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
func smoothPathsBetweenDoors(navigationGraph *maps.NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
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
func doorApproachPoint(door, neighbor *maps.NavigationNode) math.Vector {
	if point, ok := maps.DoorApproachPoint(door.Bound, neighbor.Bound); ok {
		return point
	}

	return door.Center
}

// smoothPathSegment smooths a run of triangles within a single room.
func smoothPathSegment(navigationGraph *maps.NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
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

func constructPortals(navigationGraph *maps.NavigationGraph, path []int, startPoint, endPoint math.Vector) []Portal {
	if len(path) == 0 {
		return nil
	}

	// Initialize portals list with start portal
	portals := []Portal{{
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
		portals = append(portals, Portal{
			Left:  left,
			Right: right,
		})
	}

	// Add end portal
	portals = append(portals, Portal{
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

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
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

type Portal struct {
	Left  math.Vector
	Right math.Vector
}
