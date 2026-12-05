package navmesh

import (
	"math/rand/v2"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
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
func lGraph() *NavigationGraph {
	triangles := map[int][]math.Vector{
		1: {v(0, 0), v(10, 0), v(10, 10)},   // A, upper right
		2: {v(0, 0), v(10, 10), v(0, 10)},   // A, lower left
		3: {v(10, 0), v(20, 0), v(20, 10)},  // B, upper right
		4: {v(10, 0), v(20, 10), v(10, 10)}, // B, lower left
		5: {v(10, 10), v(20, 10), v(20, 20)},
		6: {v(10, 10), v(20, 20), v(10, 20)},
	}

	// Node 0 is left out, so that the ids are the numbers in the picture above
	graph := &NavigationGraph{Nodes: make([]*NavigationNode, len(triangles)+1)}
	for id, vertices := range triangles {
		center := vertices[0].Add(vertices[1]).Add(vertices[2]).Divs(3)
		graph.Nodes[id] = &NavigationNode{Bound: Bound{ID: id, Vertices: vertices}, Center: center}
	}

	connect := func(from, to int, a, b math.Vector) {
		graph.Edges = append(graph.Edges, &NavigationEdge{From: from, To: to, Crossing: Edge{From: a, To: b}})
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

	path := new(searcher).find(adjacency(graph), 2, 6, v(2, 8), v(12, 19), nil, nil)
	assert.Equal(t, []int{2, 1, 4, 5, 6}, path)
}

func TestSearchSameNode(t *testing.T) {
	path := new(searcher).find(adjacency(lGraph()), 4, 4, v(15, 6), v(14, 8), nil, nil)
	assert.Equal(t, []int{4}, path)
}

func TestSearchDisconnected(t *testing.T) {
	graph := lGraph()
	graph.Nodes = append(graph.Nodes, &NavigationNode{Bound: Bound{ID: 7, Vertices: []math.Vector{v(100, 100), v(110, 100), v(100, 110)}}})

	assert.Nil(t, new(searcher).find(adjacency(graph), 2, 7, v(2, 8), v(102, 102), nil, nil))
}

func TestSearchAvoidsBlockedSpots(t *testing.T) {
	graph := lGraph()

	// A spot covering all of square B leaves no way from A to C
	blocked := []Obstruction{{Position: v(15, 5), Reach: 12}}
	assert.Nil(t, new(searcher).find(adjacency(graph), 2, 6, v(2, 8), v(12, 19), blocked, nil))

	// A spot far away from the strip changes nothing
	far := []Obstruction{{Position: v(500, 500), Reach: 12}}
	assert.Equal(t, []int{2, 1, 4, 5, 6}, new(searcher).find(adjacency(graph), 2, 6, v(2, 8), v(12, 19), far, nil))
}

func TestLegBlocked(t *testing.T) {
	spot := []Obstruction{{Position: v(10, 0), Reach: 3}}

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
	crossing := Edge{From: v(10, -10), To: v(10, 10)}

	// A straight line crosses the segment where it meets it
	mathtest.AssertVectorNear(t, v(10, 2.5), crossingPoint(v(0, 0), v(20, 5), crossing), 0.01)

	// A line that misses the segment is pulled to its nearest end
	mathtest.AssertVectorNear(t, v(10, 10), crossingPoint(v(0, 30), v(20, 30), crossing), 0.01)

	// A degenerate segment is its only point
	point := Edge{From: v(3, 4), To: v(3, 4)}
	assert.Equal(t, v(3, 4), crossingPoint(v(0, 0), v(10, 10), point))
}

func TestClearCrossingPoint(t *testing.T) {
	crossing := Edge{From: v(10, -16), To: v(10, 16)}

	point, ok := clearCrossingPoint(v(0, 0), v(20, 0), crossing, nil)
	require.True(t, ok)
	mathtest.AssertVectorNear(t, v(10, 0), point, 0.01)

	// A spot in the middle of the crossing pushes the point toward one of its ends
	blocked := []Obstruction{{Position: v(10, 0), Reach: 6}}
	point, ok = clearCrossingPoint(v(0, 0), v(20, 0), crossing, blocked)
	require.True(t, ok)
	assert.False(t, legBlocked(v(0, 0), point, blocked))
	assert.InDelta(t, 10, point.X, 0.01)
	assert.GreaterOrEqual(t, math.Abs32(point.Y), float32(6))

	// A spot covering the whole crossing leaves nothing
	_, ok = clearCrossingPoint(v(0, 0), v(20, 0), crossing, []Obstruction{{Position: v(10, 0), Reach: 40}})
	assert.False(t, ok)
}

func TestSearcherPath(t *testing.T) {
	s := &searcher{info: []nodeInfo{{}, {id: 1, parent: -1}, {id: 2, parent: 1}, {id: 3, parent: 2}}}

	assert.Equal(t, []int{1, 2, 3}, s.path(3))
	assert.Equal(t, []int{1}, s.path(1))
}

// A searcher is used for one search after another, and what one wrote down is nothing to
// the next: each finds what a new searcher finds, whichever searches went before it.
func TestSearcherIsUsedAgain(t *testing.T) {
	neighbors := adjacency(lGraph())
	searches := []struct {
		from, to    int
		start, goal math.Vector
		blocked     []Obstruction
	}{
		{2, 6, v(2, 8), v(12, 19), nil},
		{4, 4, v(15, 6), v(14, 8), nil},
		{2, 6, v(2, 8), v(12, 19), []Obstruction{{Position: v(12, 12), Reach: 1}}},
		{6, 2, v(12, 19), v(2, 8), nil},
		{2, 6, v(2, 8), v(12, 19), nil},
	}

	used := new(searcher)
	for range 3 {
		for i, search := range searches {
			expected := new(searcher).find(neighbors, search.from, search.to, search.start, search.goal, search.blocked, nil)
			assert.Equal(t, expected, used.find(neighbors, search.from, search.to, search.start, search.goal, search.blocked, nil), "search %d", i)
		}
	}

	// The numbers of the searches come round without one being taken for another
	used.search = ^uint32(0)
	assert.Equal(t, []int{2, 1, 4, 5, 6}, used.find(neighbors, 2, 6, v(2, 8), v(12, 19), nil, nil))
	assert.Equal(t, uint32(1), used.search)
}

// Two routes of exactly the same length lead from node 1 to node 4, one through node 2 above
// the straight line and one through node 3 below it. The search always takes the lower id.
func TestSearchBreaksTiesByID(t *testing.T) {
	graph := &NavigationGraph{Nodes: make([]*NavigationNode, 5)}
	for id := 1; id <= 4; id++ {
		graph.Nodes[id] = &NavigationNode{Bound: Bound{ID: id}}
	}

	connect := func(from, to int, p math.Vector) {
		graph.Edges = append(graph.Edges, &NavigationEdge{From: from, To: to, Crossing: Edge{From: p, To: p}})
	}
	connect(1, 3, v(10, -5))
	connect(1, 2, v(10, 5))
	connect(3, 4, v(15, -5))
	connect(2, 4, v(15, 5))

	for range 100 {
		require.Equal(t, []int{1, 2, 4}, new(searcher).find(adjacency(graph), 1, 4, v(0, 0), v(20, 0), nil, nil))
	}
}

// crossingPointSearch is what crossingPoint was: a ternary search of the segment for the
// point that makes the path shortest, which the exact point is held to.
func crossingPointSearch(from, to math.Vector, crossing Edge) math.Vector {
	span := crossing.To.Sub(crossing.From)
	length := func(t float32) float32 {
		point := crossing.From.Add(span.Muls(t))
		return point.Sub(from).Len() + to.Sub(point).Len()
	}

	lo, hi := float32(0), float32(1)
	for range 60 {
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

func TestCrossingPointIsTheShortestPath(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	point := func() math.Vector { return v(float32(rng.IntN(400)-200), float32(rng.IntN(400)-200)) }

	for range 5000 {
		crossing := Edge{From: point(), To: point()}
		from, to := point(), point()
		if crossing.From.Equal(crossing.To) {
			continue
		}

		length := func(p math.Vector) float32 { return p.Sub(from).Len() + to.Sub(p).Len() }

		got, want := crossingPoint(from, to, crossing), crossingPointSearch(from, to, crossing)
		assert.LessOrEqual(t, length(got), length(want)+0.01, "from %v to %v across %v", from, to, crossing)

		// And it is on the segment
		span := crossing.To.Sub(crossing.From)
		along := got.Sub(crossing.From).Dot(span) / span.Dot(span)
		assert.InDelta(t, 0.5, along, 0.5+1e-4)
	}

	// Both ends on the line of the crossing: the path is straight whichever point it takes
	crossing := Edge{From: v(0, 0), To: v(10, 0)}
	got := crossingPoint(v(-5, 0), v(3, 0), crossing)
	assert.InDelta(t, 0, got.Y, 1e-6)
	assert.GreaterOrEqual(t, got.X, float32(0))
	assert.LessOrEqual(t, got.X, float32(10))
}
