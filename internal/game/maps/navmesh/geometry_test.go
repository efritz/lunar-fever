package navmesh

import (
	stdmath "math"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

// polygonArea returns the unsigned area of the given polygon (shoelace formula).
func polygonArea(vertices []math.Vector) float64 {
	var sum float64
	for i, a := range vertices {
		b := vertices[nextVertexIndex(i, len(vertices))]
		sum += float64(a.X)*float64(b.Y) - float64(b.X)*float64(a.Y)
	}

	return stdmath.Abs(sum) / 2
}

func boundsArea(bounds []Bound) float64 {
	var total float64
	for _, b := range bounds {
		total += polygonArea(b.Vertices)
	}

	return total
}

// tileBound returns the clockwise (in y-down coordinates) single tile bound used by partitionRooms.
func tileBound(row, col int) Bound {
	return newBound(vec(col, row), vec(col+1, row), vec(col+1, row+1), vec(col, row+1))
}

func TestVertexIndexes(t *testing.T) {
	assert.Equal(t, 1, nextVertexIndex(0, 4))
	assert.Equal(t, 0, nextVertexIndex(3, 4))
	assert.Equal(t, 3, prevVertexIndex(0, 4))
	assert.Equal(t, 2, prevVertexIndex(3, 4))
}

func TestIsAxisAlignedColinearLine(t *testing.T) {
	testCases := []struct {
		name     string
		vertices []math.Vector
		expected bool
	}{
		{"same x", []math.Vector{v(1, 0), v(1, 5), v(1, -3)}, true},
		{"same y", []math.Vector{v(0, 2), v(4, 2), v(9, 2)}, true},
		{"corner", []math.Vector{v(0, 0), v(1, 0), v(1, 1)}, false},
		{"diagonal", []math.Vector{v(0, 0), v(1, 1), v(2, 2)}, false},
		{"single", []math.Vector{v(3, 4)}, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, isAxisAlignedColinearLine(testCase.vertices...))
		})
	}
}

func TestAxisAlignedSegmentsOverlap(t *testing.T) {
	testCases := []struct {
		name           string
		i, ii, j, jj   math.Vector
		expectedResult bool
	}{
		{"vertical overlap", v(0, 0), v(0, 10), v(0, 5), v(0, 15), true},
		{"vertical overlap reversed", v(0, 10), v(0, 0), v(0, 15), v(0, 5), true},
		{"vertical touching endpoints", v(0, 0), v(0, 10), v(0, 10), v(0, 20), false},
		{"vertical different x", v(0, 0), v(0, 10), v(1, 0), v(1, 10), false},
		{"horizontal contained", v(0, 0), v(10, 0), v(2, 0), v(3, 0), true},
		{"horizontal disjoint", v(0, 0), v(10, 0), v(11, 0), v(20, 0), false},
		{"perpendicular", v(0, 0), v(10, 0), v(5, -5), v(5, 5), false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expectedResult, axisAlignedSegmentsOverlap(testCase.i, testCase.ii, testCase.j, testCase.jj))
		})
	}
}

func TestRemoveCollinearVertices(t *testing.T) {
	testCases := []struct {
		name     string
		input    []math.Vector
		expected []math.Vector
	}{
		{
			name:     "already simple",
			input:    []math.Vector{v(0, 0), v(1, 0), v(1, 1), v(0, 1)},
			expected: []math.Vector{v(0, 0), v(1, 0), v(1, 1), v(0, 1)},
		},
		{
			name:     "midpoint on top edge",
			input:    []math.Vector{v(0, 0), v(1, 0), v(2, 0), v(2, 1), v(0, 1)},
			expected: []math.Vector{v(0, 0), v(2, 0), v(2, 1), v(0, 1)},
		},
		{
			name:     "wraparound with last two and first",
			input:    []math.Vector{v(0, 0), v(4, 0), v(4, 2), v(0, 2), v(0, 1)},
			expected: []math.Vector{v(0, 0), v(4, 0), v(4, 2), v(0, 2)},
		},
		{
			name:     "wraparound with last and first two",
			input:    []math.Vector{v(1, 0), v(2, 0), v(2, 1), v(0, 1), v(0, 0)},
			expected: []math.Vector{v(2, 0), v(2, 1), v(0, 1), v(0, 0)},
		},
		{
			name:     "too few to simplify",
			input:    []math.Vector{v(0, 0), v(1, 0)},
			expected: []math.Vector{v(0, 0), v(1, 0)},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := removeCollinearVertices(testCase.input)
			assert.Equal(t, testCase.expected, got)
			assert.Equal(t, polygonArea(testCase.input), polygonArea(got))
		})
	}
}

func TestMergeBoundsStrip(t *testing.T) {
	bounds := []Bound{tileBound(0, 0), tileBound(0, 1), tileBound(0, 2)}

	merged := simplifyBounds(mergeBounds(bounds, nil))
	require.Len(t, merged, 1)
	assert.Len(t, merged[0].Vertices, 4)
	assert.Equal(t, float64(3*64*64), polygonArea(merged[0].Vertices))
}

func TestMergeBoundsSquare(t *testing.T) {
	var bounds []Bound
	for row := range 3 {
		for col := range 3 {
			bounds = append(bounds, tileBound(row, col))
		}
	}

	merged := simplifyBounds(mergeBounds(bounds, nil))
	assert.Equal(t, float64(9*64*64), boundsArea(merged))
	// Merging must not produce holes, so a 3x3 block may be left as more than one
	// polygon, but never fewer vertices than a rectangle.
	for _, b := range merged {
		assert.GreaterOrEqual(t, len(b.Vertices), 4)
	}
}

func TestMergeBoundsBlockedByObstacle(t *testing.T) {
	bounds := []Bound{tileBound(0, 0), tileBound(0, 1)}
	wall := newEdge(vec(1, 0), vec(1, 1))

	merged := mergeBounds(bounds, []Edge{wall})
	assert.Len(t, merged, 2)
}

func TestMergeBoundsDiagonalNotMerged(t *testing.T) {
	// Tiles that touch only at a corner share a single vertex
	bounds := []Bound{tileBound(0, 0), tileBound(1, 1)}
	assert.Len(t, mergeBounds(bounds, nil), 2)
}

func TestTriangulatePreservesArea(t *testing.T) {
	testCases := []struct {
		name     string
		vertices []math.Vector
	}{
		{"triangle", []math.Vector{v(0, 0), v(10, 0), v(0, 10)}},
		{"square", []math.Vector{v(0, 0), v(10, 0), v(10, 10), v(0, 10)}},
		{"L shape", []math.Vector{v(0, 0), v(20, 0), v(20, 10), v(10, 10), v(10, 20), v(0, 20)}},
		{"U shape", []math.Vector{v(0, 0), v(10, 0), v(10, 20), v(20, 20), v(20, 0), v(30, 0), v(30, 30), v(0, 30)}},
		{"square with split edge", []math.Vector{v(0, 0), v(5, 0), v(10, 0), v(10, 10), v(0, 10)}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			expectedArea := polygonArea(testCase.vertices)
			input := append([]math.Vector(nil), testCase.vertices...)

			triangles := triangulate([]Bound{newBound(input...)})
			require.Len(t, triangles, len(testCase.vertices)-2)
			for _, triangle := range triangles {
				require.Len(t, triangle.Vertices, 3)
				assert.Greater(t, polygonArea(triangle.Vertices), 0.0, "degenerate triangle %v", triangle.Vertices)
			}
			assert.InDelta(t, expectedArea, boundsArea(triangles), 1e-6)
		})
	}
}

func TestTriangulatePolygonTooFewVertices(t *testing.T) {
	assert.Panics(t, func() { triangulatePolygon([]math.Vector{v(0, 0), v(1, 0)}) })
}

func TestPointInTriangle(t *testing.T) {
	a, b, c := v(0, 0), v(10, 0), v(0, 10)

	assert.True(t, math.PointInTriangle(a, b, c, v(2, 2)))
	assert.True(t, math.PointInTriangle(a, b, c, v(1, 1)))
	assert.False(t, math.PointInTriangle(a, b, c, v(6, 6)))
	assert.False(t, math.PointInTriangle(a, b, c, v(-1, 1)))
	assert.False(t, math.PointInTriangle(a, b, c, v(1, -1)))
}

func TestMergeAdjoiningEdges(t *testing.T) {
	edges := []Edge{
		newEdge(vec(1, 0), vec(2, 0)),
		newEdge(vec(0, 0), vec(1, 0)),
		newEdge(vec(2, 0), vec(3, 0)),
		newEdge(vec(5, 5), vec(5, 6)), // unrelated vertical door
		newEdge(vec(3, 0), vec(3, 1)), // touches the end but turns a corner
	}

	merged := mergeAdjoiningEdges(edges)
	assert.ElementsMatch(t, []Edge{
		newEdge(vec(0, 0), vec(3, 0)),
		newEdge(vec(5, 5), vec(5, 6)),
		newEdge(vec(3, 0), vec(3, 1)),
	}, merged)
}

func TestWallRuns(t *testing.T) {
	walls := []Edge{
		newEdge(vec(1, 0), vec(2, 0)),
		newEdge(vec(0, 0), vec(1, 0)),
		newEdge(vec(1, 0), vec(2, 0)), // recorded on the tile on the other side as well
		newEdge(vec(2, 0), vec(3, 0)),
		newEdge(vec(3, 0), vec(3, 1)), // touches the end but turns a corner
		newEdge(vec(5, 0), vec(6, 0)), // on the same line, past a gap
		newEdge(vec(0, 1), vec(1, 1)), // beside the first, on another line
		newEdge(vec(3, 2), vec(3, 3)), // on the line of the corner, past a gap
		newEdge(vec(3, 3), vec(3, 4)),
	}
	given := slices.Clone(walls)

	assert.Equal(t, []Edge{
		newEdge(vec(0, 0), vec(3, 0)),
		newEdge(vec(5, 0), vec(6, 0)),
		newEdge(vec(0, 1), vec(1, 1)),
		newEdge(vec(3, 0), vec(3, 1)),
		newEdge(vec(3, 2), vec(3, 4)),
	}, wallRuns(walls))

	assert.Equal(t, given, walls, "the walls are left as they were given")
	assert.Empty(t, wallRuns(nil))
}

// The runs of a set of walls leave the same polygon of a room as the walls do, with a door
// at the end of a run, in the middle of one, or nowhere. Each wall here reaches the rim of
// the room or a wall given before it, as every wall of a tile map does.
func TestWallRunsCoverWhatTheirWallsCover(t *testing.T) {
	room := newBound(vec(0, 0), vec(6, 0), vec(6, 6), vec(0, 6))
	walls := []Edge{
		newEdge(vec(0, 2), vec(1, 2)), newEdge(vec(1, 2), vec(2, 2)), newEdge(vec(2, 2), vec(3, 2)),
		newEdge(vec(1, 2), vec(2, 2)),
		newEdge(vec(4, 0), vec(4, 1)), newEdge(vec(4, 1), vec(4, 2)),
		newEdge(vec(2, 5), vec(2, 6)), newEdge(vec(2, 4), vec(2, 5)),
	}

	for name, doors := range map[string][]Edge{
		"no door":                       nil,
		"door at the end of a run":      {newEdge(vec(3, 2), vec(4, 2))},
		"door at the middle of a run":   {newEdge(vec(1, 2), vec(1, 3))},
		"door at the start of two runs": {newEdge(vec(2, 3), vec(2, 4)), newEdge(vec(4, 2), vec(4, 3))},
	} {
		t.Run(name, func(t *testing.T) {
			byWall := subtract([]Bound{room}, walls, doors, nil)
			byRun := subtract([]Bound{room}, wallRuns(walls), doors, nil)

			assert.Equal(t, byWall, byRun)
		})
	}
}

func TestSplitPolygon(t *testing.T) {
	square := []math.Vector{v(0, 0), v(10, 0), v(10, 10), v(0, 10)}

	// An edge lying along the top side whose endpoint falls strictly inside it
	split, ok := splitPolygon(square, newEdge(v(4, 0), v(20, 0)))
	require.True(t, ok)
	assert.Len(t, split, 5)
	assert.Contains(t, split, v(4, 0))
	assert.Equal(t, polygonArea(square), polygonArea(split))

	// An edge that does not lie along any side
	_, ok = splitPolygon(square, newEdge(v(4, 4), v(6, 4)))
	assert.False(t, ok)

	// An edge whose endpoints coincide with existing vertices
	_, ok = splitPolygon(square, newEdge(v(0, 0), v(10, 0)))
	assert.False(t, ok)
}

func TestExpandWallEdge(t *testing.T) {
	e := obstacleExtents

	vertical := expandWallEdge(newEdge(v(64, 0), v(64, 64)), nil)
	assert.Equal(t, []math.Vector{v(64-e, -e), v(64+e, -e), v(64+e, 64+e), v(64-e, 64+e)}, vertical.Vertices)

	// Endpoints shared with a door are not extended along the wall
	horizontal := expandWallEdge(newEdge(v(0, 64), v(64, 64)), map[math.Vector]any{v(64, 64): nil})
	assert.Equal(t, []math.Vector{v(-e, 64-e), v(64, 64-e), v(64, 64+e), v(-e, 64+e)}, horizontal.Vertices)

	assert.Panics(t, func() { expandWallEdge(newEdge(v(0, 64), v(0, 0)), nil) })
	assert.Panics(t, func() { expandWallEdge(newEdge(v(64, 0), v(0, 0)), nil) })
	assert.Panics(t, func() { expandWallEdge(newEdge(v(0, 0), v(64, 64)), nil) })
}

func TestExpandDoorEdge(t *testing.T) {
	e := obstacleExtents

	vertical := expandDoorEdge(newEdge(v(64, 0), v(64, 64)))
	assert.Equal(t, []math.Vector{v(64-e, 0), v(64+e, 0), v(64+e, 64), v(64-e, 64)}, vertical.Vertices)

	horizontal := expandDoorEdge(newEdge(v(0, 64), v(64, 64)))
	assert.Equal(t, []math.Vector{v(0, 64-e), v(64, 64-e), v(64, 64+e), v(0, 64+e)}, horizontal.Vertices)

	assert.Panics(t, func() { expandDoorEdge(newEdge(v(0, 64), v(0, 0))) })
	assert.Panics(t, func() { expandDoorEdge(newEdge(v(64, 0), v(0, 0))) })
	assert.Panics(t, func() { expandDoorEdge(newEdge(v(0, 0), v(64, 64))) })
}

func TestDiff(t *testing.T) {
	square := newBound(v(0, 0), v(100, 0), v(100, 100), v(0, 100))

	t.Run("disjoint", func(t *testing.T) {
		result := diff(square, newBound(v(200, 200), v(300, 200), v(300, 300), v(200, 300)))
		require.Len(t, result, 1)
		assert.InDelta(t, 100*100, boundsArea(result), 1e-3)
	})

	t.Run("covered", func(t *testing.T) {
		assert.Empty(t, diff(square, newBound(v(-1, -1), v(101, -1), v(101, 101), v(-1, 101))))
	})

	t.Run("half", func(t *testing.T) {
		result := diff(square, newBound(v(50, -10), v(110, -10), v(110, 110), v(50, 110)))
		require.Len(t, result, 1)
		assert.InDelta(t, 50*100, boundsArea(result), 1e-3)

		// Closed rings have their repeated vertex dropped
		vertices := result[0].Vertices
		assert.False(t, vertices[0].Equal(vertices[len(vertices)-1]))
	})
}

func TestSubtractShrinksRoomByInset(t *testing.T) {
	room := newBound(vec(0, 0), vec(2, 0), vec(2, 2), vec(0, 2))
	walls := []Edge{
		newEdge(vec(0, 0), vec(1, 0)), newEdge(vec(1, 0), vec(2, 0)),
		newEdge(vec(0, 2), vec(1, 2)), newEdge(vec(1, 2), vec(2, 2)),
		newEdge(vec(0, 0), vec(0, 1)), newEdge(vec(0, 1), vec(0, 2)),
		newEdge(vec(2, 0), vec(2, 1)), newEdge(vec(2, 1), vec(2, 2)),
	}

	result := subtract([]Bound{room}, walls, nil, nil)
	side := float64(2*64 - 2*obstacleExtents)
	assert.InDelta(t, side*side, boundsArea(result), 1e-2)
}

func TestSubtractObstacleOnBoundary(t *testing.T) {
	room := newBound(v(0, 0), v(200, 0), v(200, 200), v(0, 200))
	fixture := newBound(v(0, 90), v(20, 90), v(20, 110), v(0, 110))

	// The inflated fixture pokes out of the room's west side, so it leaves a notch
	result := subtract([]Bound{room}, nil, nil, []Bound{fixture})
	notchWidth := float64(20 + obstacleExtents)
	notchHeight := float64(20 + 2*obstacleExtents)
	assert.InDelta(t, 200*200-notchWidth*notchHeight, boundsArea(result), 1e-2)
}

func TestSubtractFixture(t *testing.T) {
	room := newBound(v(0, 0), v(200, 0), v(200, 200), v(0, 200))
	fixture := newBound(v(90, 90), v(110, 90), v(110, 110), v(90, 110))

	result := subtract([]Bound{room}, nil, nil, []Bound{fixture})
	hole := float64(20 + 2*obstacleExtents)
	assert.InDelta(t, 200*200-hole*hole, boundsArea(result), 1e-2)

	// The room is cut in two around the hole, and no part of what is left covers the hole.
	assert.Len(t, result, 2)
	center := v(100, 100)
	for _, triangle := range triangulate(result) {
		assert.False(t, math.PointInTriangle(triangle.Vertices[0], triangle.Vertices[1], triangle.Vertices[2], center), "triangle %v covers the hole", triangle.Vertices)
	}
}

func TestNewNavigationNodeCenter(t *testing.T) {
	node := newNavigationNode(newBound(v(0, 0), v(30, 0), v(0, 30)), true)
	assert.True(t, node.Door)
	assert.Equal(t, v(10, 10), node.Center)
}

func TestEdgeExistsOnBound(t *testing.T) {
	b := newBound(v(0, 0), v(10, 0), v(10, 10))
	assert.True(t, edgeExistsOnBound(b, newEdge(v(0, 0), v(10, 0))))
	assert.True(t, edgeExistsOnBound(b, newEdge(v(10, 0), v(0, 0))))
	assert.True(t, edgeExistsOnBound(b, newEdge(v(10, 10), v(0, 0))), "wraparound edge")
	assert.False(t, edgeExistsOnBound(b, newEdge(v(0, 0), v(5, 0))))
}

func TestSharedFreeEdge(t *testing.T) {
	a := newBound(v(0, 0), v(10, 0), v(10, 10))
	b := newBound(v(10, 10), v(10, 0), v(20, 5))

	crossing, ok := sharedFreeEdge(a, b, nil)
	require.True(t, ok)
	assert.ElementsMatch(t, []math.Vector{v(10, 0), v(10, 10)}, []math.Vector{crossing.From, crossing.To})

	_, ok = sharedFreeEdge(a, b, []Edge{newEdge(v(10, 0), v(10, 64))})
	assert.False(t, ok, "wall along the shared edge")

	_, ok = sharedFreeEdge(a, newBound(v(50, 50), v(60, 50), v(60, 60)), nil)
	assert.False(t, ok)
}

func TestDoorApproachPoint(t *testing.T) {
	door := expandDoorEdge(newEdge(v(64, 0), v(64, 64)))
	e := obstacleExtents

	testCases := []struct {
		name     string
		neighbor Bound
		expected math.Vector
		ok       bool
	}{
		{
			name:     "west side, full width",
			neighbor: newBound(v(0, 0), v(64-e, 0), v(64-e, 64), v(0, 64)),
			expected: v(64-e, 32),
			ok:       true,
		},
		{
			name:     "east side, narrower than the doorway",
			neighbor: newBound(v(64+e, 20), v(100, 20), v(100, 40), v(64+e, 40)),
			expected: v(64+e, 32),
			ok:       true,
		},
		{
			name:     "brushes the doorway away from its middle",
			neighbor: newBound(v(0, 0), v(64-e, 0), v(64-e, 20), v(0, 20)),
			ok:       false,
		},
		{
			name:     "far away",
			neighbor: newBound(v(500, 500), v(600, 500), v(600, 600)),
			ok:       false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			point, ok := DoorApproachPoint(door, testCase.neighbor)
			assert.Equal(t, testCase.ok, ok)
			if testCase.ok {
				assert.Equal(t, testCase.expected, point)
			}
		})
	}
}
