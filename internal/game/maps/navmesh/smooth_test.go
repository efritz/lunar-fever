package navmesh

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// smoothPath returns the points of the shortest path through the given nodes, from the start
// point to the end point, with both.
func smoothPath(navigationGraph *NavigationGraph, path []int, startPoint, endPoint math.Vector) []math.Vector {
	var s smoother
	return s.smooth([]math.Vector{startPoint}, navigationGraph, adjacency(navigationGraph), path, startPoint, endPoint)
}

func TestCrossingBetween(t *testing.T) {
	neighbors := adjacency(lGraph())

	crossing, ok := crossingBetween(neighbors, 2, 1)
	require.True(t, ok)
	assert.ElementsMatch(t, []math.Vector{v(0, 0), v(10, 10)}, []math.Vector{crossing.From, crossing.To})

	// The same edge whichever way it is asked
	crossing, ok = crossingBetween(neighbors, 1, 2)
	require.True(t, ok)
	assert.ElementsMatch(t, []math.Vector{v(0, 0), v(10, 10)}, []math.Vector{crossing.From, crossing.To})

	_, ok = crossingBetween(neighbors, 2, 6)
	assert.False(t, ok, "triangles that do not touch")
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
	mathtest.AssertVectorNear(t, v(10, 10), waypoints[1], 1e-3)
	assert.Equal(t, end, waypoints[2])
}

func TestAppendPortals(t *testing.T) {
	graph := lGraph()

	neighbors := adjacency(graph)

	assert.Nil(t, appendPortals(nil, graph, neighbors, nil, v(0, 0), v(1, 1)))

	portals := appendPortals(nil, graph, neighbors, []int{2, 1, 4, 5, 6}, v(2, 8), v(12, 19))
	require.Len(t, portals, 6, "start, four shared edges, end")
	assert.Equal(t, portal{Left: v(2, 8), Right: v(2, 8)}, portals[0])
	assert.Equal(t, portal{Left: v(12, 19), Right: v(12, 19)}, portals[len(portals)-1])

	for i, portal := range portals[1 : len(portals)-1] {
		assert.False(t, portal.Left.Equal(portal.Right), "portal %d is an edge", i+1)
	}
}
