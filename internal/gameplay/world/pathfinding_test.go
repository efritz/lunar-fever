package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lGraph returns a navigation graph over an L-shaped strip of three 10x10 squares, each split
// into two triangles:
//
//	A (0,0)-(10,10)   B (10,0)-(20,10)
//	                  C (10,10)-(20,20)
//
// The only way from A to C turns the corner at (10,10).
func lGraph() *maps.NavigationGraph {
	triangles := map[int][]math.Vector{
		1: {v(0, 0), v(10, 0), v(10, 10)},   // A, upper right
		2: {v(0, 0), v(10, 10), v(0, 10)},   // A, lower left
		3: {v(10, 0), v(20, 0), v(20, 10)},  // B, upper right
		4: {v(10, 0), v(20, 10), v(10, 10)}, // B, lower left
		5: {v(10, 10), v(20, 10), v(20, 20)},
		6: {v(10, 10), v(20, 20), v(10, 20)},
	}

	graph := &maps.NavigationGraph{Nodes: map[int]*maps.NavigationNode{}}
	for id, vertices := range triangles {
		center := vertices[0].Add(vertices[1]).Add(vertices[2]).Divs(3)
		graph.Nodes[id] = &maps.NavigationNode{Bound: maps.Bound{ID: id, Vertices: vertices}, Center: center}
	}

	connect := func(from, to int, a, b math.Vector) {
		graph.Edges = append(graph.Edges, &maps.NavigationEdge{From: from, To: to, Crossing: maps.Edge{From: a, To: b}})
	}
	connect(1, 2, v(0, 0), v(10, 10))
	connect(1, 4, v(10, 0), v(10, 10))
	connect(3, 4, v(10, 0), v(20, 10))
	connect(4, 5, v(20, 10), v(10, 10))
	connect(5, 6, v(10, 10), v(20, 20))

	return graph
}

func TestSearchFindsOnlyRoute(t *testing.T) {
	graph := lGraph()

	path := search(graph, 2, 6, v(2, 8), v(12, 19), nil)
	assert.Equal(t, []int{2, 1, 4, 5, 6}, path)
}

func TestSearchSameNode(t *testing.T) {
	path := search(lGraph(), 4, 4, v(15, 6), v(14, 8), nil)
	assert.Equal(t, []int{4}, path)
}

func TestSearchDisconnected(t *testing.T) {
	graph := lGraph()
	graph.Nodes[7] = &maps.NavigationNode{Bound: maps.Bound{ID: 7, Vertices: []math.Vector{v(100, 100), v(110, 100), v(100, 110)}}}

	assert.Nil(t, search(graph, 2, 7, v(2, 8), v(102, 102), nil))
}

func TestSearchAvoidsBlockedSpots(t *testing.T) {
	graph := lGraph()

	// A spot covering all of square B leaves no way from A to C
	blocked := []blockedSpot{{position: v(15, 5), reach: 12}}
	assert.Nil(t, search(graph, 2, 6, v(2, 8), v(12, 19), blocked))

	// A spot far away from the strip changes nothing
	far := []blockedSpot{{position: v(500, 500), reach: 12}}
	assert.Equal(t, []int{2, 1, 4, 5, 6}, search(graph, 2, 6, v(2, 8), v(12, 19), far))
}

func TestLegBlocked(t *testing.T) {
	spot := []blockedSpot{{position: v(10, 0), reach: 3}}

	for _, tc := range []struct {
		name     string
		from, to math.Vector
		expected bool
	}{
		{"passes through", v(0, 0), v(20, 0), true},
		{"passes within reach", v(0, 2), v(20, 2), true},
		{"passes outside reach", v(0, 5), v(20, 5), false},
		{"stops short", v(0, 0), v(5, 0), false},
		{"leaves the spot", v(10, 1), v(10, 20), false},
		{"zero length", v(10, 0), v(10, 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, legBlocked(tc.from, tc.to, spot))
		})
	}

	assert.False(t, legBlocked(v(0, 0), v(20, 0), nil), "no spots")
}

func TestCrossingPoint(t *testing.T) {
	crossing := maps.Edge{From: v(10, -10), To: v(10, 10)}

	// A straight line crosses the segment where it meets it
	assertVectorNear(t, v(10, 2.5), crossingPoint(v(0, 0), v(20, 5), crossing), 0.01)

	// A line that misses the segment is pulled to its nearest end
	assertVectorNear(t, v(10, 10), crossingPoint(v(0, 30), v(20, 30), crossing), 0.01)

	// A degenerate segment is its only point
	point := maps.Edge{From: v(3, 4), To: v(3, 4)}
	assert.Equal(t, v(3, 4), crossingPoint(v(0, 0), v(10, 10), point))
}

func TestClearCrossingPoint(t *testing.T) {
	crossing := maps.Edge{From: v(10, -16), To: v(10, 16)}

	point, ok := clearCrossingPoint(v(0, 0), v(20, 0), crossing, nil)
	require.True(t, ok)
	assertVectorNear(t, v(10, 0), point, 0.01)

	// A spot in the middle of the crossing pushes the point toward one of its ends
	blocked := []blockedSpot{{position: v(10, 0), reach: 6}}
	point, ok = clearCrossingPoint(v(0, 0), v(20, 0), crossing, blocked)
	require.True(t, ok)
	assert.False(t, legBlocked(v(0, 0), point, blocked))
	assert.InDelta(t, 10, point.X, 0.01)
	assert.GreaterOrEqual(t, abs32(point.Y), float32(6))

	// A spot covering the whole crossing leaves nothing
	_, ok = clearCrossingPoint(v(0, 0), v(20, 0), crossing, []blockedSpot{{position: v(10, 0), reach: 40}})
	assert.False(t, ok)
}

func abs32(f float32) float32 {
	if f < 0 {
		return -f
	}

	return f
}

func TestReconstructPath(t *testing.T) {
	nodes := map[int]*nodeInfo{
		1: {id: 1, parent: -1},
		2: {id: 2, parent: 1},
		3: {id: 3, parent: 2},
	}

	assert.Equal(t, []int{1, 2, 3}, reconstructPath(nodes[3], nodes))
	assert.Equal(t, []int{1}, reconstructPath(nodes[1], nodes))
}

func TestFindSharedEdge(t *testing.T) {
	t1 := []math.Vector{v(0, 0), v(10, 0), v(10, 10)}
	t2 := []math.Vector{v(0, 0), v(10, 10), v(0, 10)}
	t3 := []math.Vector{v(50, 50), v(60, 50), v(50, 60)}

	shared := findSharedEdge(t1, t2)
	require.Len(t, shared, 2)
	assert.ElementsMatch(t, []math.Vector{v(0, 0), v(10, 10)}, shared)

	assert.Nil(t, findSharedEdge(t1, t3))
	assert.Panics(t, func() { findSharedEdge(t1[:2], t2) })
}

func TestOrientPortalPoints(t *testing.T) {
	// The funnel works in the y-up sense of triarea2: walking in +x, left is toward +y
	left, right := orientPortalPoints(v(10, -5), v(10, 5), v(0, 0), v(20, 0))
	assert.Equal(t, v(10, 5), left)
	assert.Equal(t, v(10, -5), right)

	// The order of the edge's points does not matter
	left, right = orientPortalPoints(v(10, 5), v(10, -5), v(0, 0), v(20, 0))
	assert.Equal(t, v(10, 5), left)
	assert.Equal(t, v(10, -5), right)

	// Walking the other way swaps them
	left, right = orientPortalPoints(v(10, -5), v(10, 5), v(20, 0), v(0, 0))
	assert.Equal(t, v(10, -5), left)
	assert.Equal(t, v(10, 5), right)
}

func TestSmoothPathStraight(t *testing.T) {
	graph := lGraph()

	// Within square A the straight line is clear
	waypoints := smoothPath(graph, []int{2, 1}, v(2, 8), v(8, 2))
	assert.Equal(t, []math.Vector{v(2, 8), v(8, 2)}, waypoints)

	// The same node at both ends
	waypoints = smoothPath(graph, []int{4}, v(15, 6), v(14, 8))
	assert.Equal(t, []math.Vector{v(15, 6), v(14, 8)}, waypoints)
}

func TestSmoothPathTurnsCorner(t *testing.T) {
	graph := lGraph()
	start, end := v(2, 8), v(12, 19)

	waypoints := smoothPath(graph, []int{2, 1, 4, 5, 6}, start, end)
	require.Len(t, waypoints, 3)
	assert.Equal(t, start, waypoints[0])
	assertVectorNear(t, v(10, 10), waypoints[1], 1e-3)
	assert.Equal(t, end, waypoints[2])
}

func TestConstructPortals(t *testing.T) {
	graph := lGraph()

	assert.Nil(t, constructPortals(graph, nil, v(0, 0), v(1, 1)))

	portals := constructPortals(graph, []int{2, 1, 4, 5, 6}, v(2, 8), v(12, 19))
	require.Len(t, portals, 6, "start, four shared edges, end")
	assert.Equal(t, Portal{Left: v(2, 8), Right: v(2, 8)}, portals[0])
	assert.Equal(t, Portal{Left: v(12, 19), Right: v(12, 19)}, portals[len(portals)-1])

	for i, portal := range portals[1 : len(portals)-1] {
		assert.False(t, portal.Left.Equal(portal.Right), "portal %d is an edge", i+1)
	}
}

func TestPathfindingComponentPatience(t *testing.T) {
	component := &PathfindingComponent{}
	assert.Equal(t, DefaultNpcPatienceMs, component.patience())
	assert.False(t, component.Blocked())
	assert.False(t, component.Stuck())

	component.BlockedMs = DefaultNpcPatienceMs
	component.StuckMs = DefaultNpcPatienceMs - 1
	assert.True(t, component.Blocked())
	assert.False(t, component.Stuck())

	component = &PathfindingComponent{Patience: 100, NpcProgress: NpcProgress{BlockedMs: 99, StuckMs: 100}}
	assert.Equal(t, int64(100), component.patience())
	assert.False(t, component.Blocked())
	assert.True(t, component.Stuck())
}

func TestPathfindingComponentBlockedSpots(t *testing.T) {
	component := &PathfindingComponent{}
	assert.Empty(t, component.BlockedSpots())

	blockSpot(component, v(100, 100))
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach, component.blockedSpots[0].reach)
	assert.Equal(t, blockedSpotGraceMs, component.blockedSpots[0].remainingMs)

	// Blocked again near the same place widens the spot and follows the body
	blockSpot(component, v(110, 100))
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach+blockedSpotReachStep, component.blockedSpots[0].reach)
	assert.Equal(t, v(110, 100), component.blockedSpots[0].position)

	// The reach stops growing
	for i := 0; i < 20; i++ {
		blockSpot(component, v(110, 100))
	}
	assert.Equal(t, maxBlockedSpotReach, component.blockedSpots[0].reach)

	// Somewhere else is a spot of its own
	blockSpot(component, v(300, 100))
	assert.Equal(t, []math.Vector{v(110, 100), v(300, 100)}, component.BlockedSpots())
}

func TestReleaseSpots(t *testing.T) {
	component := &PathfindingComponent{}
	blockSpot(component, v(100, 100))
	blockSpot(component, v(300, 100))

	// A body standing at the first spot keeps it while the other runs out
	occupied := []avoidanceNeighbor{{Position: v(105, 100)}}
	releaseSpots(component, occupied, blockedSpotGraceMs/2)
	assert.Len(t, component.blockedSpots, 2)

	releaseSpots(component, occupied, blockedSpotGraceMs/2)
	assert.Equal(t, []math.Vector{v(100, 100)}, component.BlockedSpots())
	assert.Equal(t, blockedSpotGraceMs, component.blockedSpots[0].remainingMs)

	// Once the body leaves the spot is released after the grace period
	releaseSpots(component, nil, blockedSpotGraceMs-1)
	assert.Len(t, component.blockedSpots, 1)
	releaseSpots(component, nil, 1)
	assert.Empty(t, component.blockedSpots)
}

// Two routes of exactly the same length lead from node 1 to node 4, one through node 2 above
// the straight line and one through node 3 below it. The search always takes the lower id.
func TestSearchBreaksTiesByID(t *testing.T) {
	graph := &maps.NavigationGraph{Nodes: map[int]*maps.NavigationNode{}}
	for id := 1; id <= 4; id++ {
		graph.Nodes[id] = &maps.NavigationNode{Bound: maps.Bound{ID: id}}
	}

	connect := func(from, to int, p math.Vector) {
		graph.Edges = append(graph.Edges, &maps.NavigationEdge{From: from, To: to, Crossing: maps.Edge{From: p, To: p}})
	}
	connect(1, 3, v(10, -5))
	connect(1, 2, v(10, 5))
	connect(3, 4, v(15, -5))
	connect(2, 4, v(15, 5))

	for i := 0; i < 100; i++ {
		require.Equal(t, []int{1, 2, 4}, search(graph, 1, 4, v(0, 0), v(20, 0), nil))
	}
}
