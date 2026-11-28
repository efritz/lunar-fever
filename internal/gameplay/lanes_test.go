package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tileCenter returns the world position of the center of a tile.
func tileCenter(row, col int) math.Vector {
	return math.Vector{X: float32(col*64 + 32), Y: float32(row*64 + 32)}
}

// nodeAt returns the id of the triangle of the navigation graph containing a point.
func nodeAt(t *testing.T, graph *maps.NavigationGraph, point math.Vector) int {
	t.Helper()

	for id, node := range graph.Nodes {
		if !node.Door && len(node.Bound.Vertices) == 3 && pointToTriangleDistance(point, node.Bound.Vertices[0], node.Bound.Vertices[1], node.Bound.Vertices[2]) == 0 {
			return id
		}
	}

	require.Failf(t, "no triangle", "no triangle contains %v", point)
	return 0
}

func TestNewLaneMap(t *testing.T) {
	base := maps.ConstructBase(NewSimulationTestMap())
	lanes := newLaneMap(base)

	// Every doorway is a lane of its own
	doors := 0
	for id, node := range base.NavigationGraph.Nodes {
		if node.Door {
			doors++
			assert.Equal(t, id, lanes.laneOf[id], "door %d", id)
		}
	}
	assert.Equal(t, 3, doors)

	// The triangles of a one-tile corridor are a single lane
	corridor := map[int]struct{}{}
	for row := 6; row <= 8; row++ {
		lane, ok := lanes.laneOf[nodeAt(t, base.NavigationGraph, tileCenter(row, 8))]
		require.True(t, ok, "corridor tile at row %d is a lane", row)
		corridor[lane] = struct{}{}
	}
	assert.Len(t, corridor, 1)

	// The middle of a room is not
	for _, point := range []math.Vector{tileCenter(3, 8), tileCenter(3, 2), tileCenter(11, 8)} {
		_, ok := lanes.laneOf[nodeAt(t, base.NavigationGraph, point)]
		assert.False(t, ok, "%v is not in a lane", point)
	}
}

func TestLaneReservations(t *testing.T) {
	base := maps.ConstructBase(NewSimulationTestMap())
	a, b := entity.Entity{ID: 1}, entity.Entity{ID: 2}

	var r laneReservations
	r.advance(base)
	require.NotNil(t, r.lanes)

	leg := laneLeg{lane: 7, enters: true, in: v(0, 0), leaves: true, out: v(0, 100)}
	r.claim(a, v(0, -20), laneCrossing{entry: v(0, 0), legs: []laneLeg{leg}})
	assert.True(t, r.holds(a, 7))
	assert.False(t, r.holds(b, 7))
	assert.False(t, r.holds(a, 8))

	// Inside the lane the npc remembers where it came in
	r.advance(base)
	inside := laneLeg{lane: 7, leaves: true, out: v(0, 100)}
	r.claim(a, v(0, 30), laneCrossing{inside: true, legs: []laneLeg{inside}})

	retreat, ok := r.retreat(a, 7, v(0, 30))
	require.True(t, ok)
	assert.InDelta(t, 30, retreat, 1e-4)

	_, ok = r.retreat(b, 7, v(0, 30))
	assert.False(t, ok, "does not hold the lane")

	// A claim lasts for the update after the one it was made on and no longer
	r.advance(base)
	assert.True(t, r.holds(a, 7))
	r.advance(base)
	assert.False(t, r.holds(a, 7))
}

func TestLaneReservationsRetreatFromStart(t *testing.T) {
	var r laneReservations
	r.advance(maps.ConstructBase(NewSimulationTestMap()))

	r.claim(entity.Entity{ID: 1}, v(0, 50), laneCrossing{inside: true, legs: []laneLeg{{lane: 3, leaves: true, out: v(0, 100)}}})
	_, ok := r.retreat(entity.Entity{ID: 1}, 3, v(0, 50))
	assert.False(t, ok, "an npc that started in the lane did not come in anywhere")
}

func TestLaneReservationsOpposingAndAhead(t *testing.T) {
	var r laneReservations
	r.advance(maps.ConstructBase(NewSimulationTestMap()))

	north, south := v(0, 0), v(0, 200)
	everyone := func(entity.Entity) bool { return true }
	nobody := func(entity.Entity) bool { return false }

	southbound := laneLeg{lane: 5, enters: true, in: north, leaves: true, out: south}
	northbound := laneLeg{lane: 5, enters: true, in: south, leaves: true, out: north}

	coming, following, me := entity.Entity{ID: 1}, entity.Entity{ID: 2}, entity.Entity{ID: 3}
	r.claim(coming, v(0, 220), laneCrossing{entry: south, legs: []laneLeg{northbound}})
	r.claim(following, v(0, -40), laneCrossing{entry: north, legs: []laneLeg{southbound}})

	myCrossing := laneCrossing{entry: north, legs: []laneLeg{southbound}}

	other, ok := r.opposing(me, v(0, -20), myCrossing, everyone)
	require.True(t, ok)
	assert.Equal(t, coming, other)

	_, ok = r.opposing(me, v(0, -20), myCrossing, nobody)
	assert.False(t, ok)

	other, ok = r.ahead(me, v(0, -20), myCrossing, everyone)
	require.True(t, ok)
	assert.Equal(t, following, other)

	// The one coming the other way is going the other way, so is never ahead
	_, ok = r.ahead(following, v(0, -40), myCrossing, func(e entity.Entity) bool { return e == coming })
	assert.False(t, ok)

	// One that has gone in is no longer waiting ahead
	r.claim(following, v(0, 20), laneCrossing{inside: true, legs: []laneLeg{{lane: 5, leaves: true, out: south}}})
	_, ok = r.ahead(me, v(0, -20), myCrossing, everyone)
	assert.False(t, ok)
}

func TestSameLanePoint(t *testing.T) {
	assert.True(t, sameLanePoint(v(0, 0), v(lanePointTolerance, 0)))
	assert.False(t, sameLanePoint(v(0, 0), v(lanePointTolerance+1, 0)))
}

func TestDistanceAlong(t *testing.T) {
	path := []math.Vector{v(0, 0), v(100, 0), v(100, 100)}

	for _, tc := range []struct {
		point    math.Vector
		expected float32
	}{
		{v(0, 0), 0},
		{v(50, 10), 50},
		{v(100, 0), 100},
		{v(110, 50), 150},
		{v(100, 200), 200},
		{v(-50, 0), 0},
	} {
		assert.InDelta(t, tc.expected, distanceAlong(path, tc.point), 1e-3, "distanceAlong(%v)", tc.point)
	}

	assert.Equal(t, float32(0), distanceAlong(path[:1], v(5, 5)))
}

func TestTruncatePath(t *testing.T) {
	path := []math.Vector{v(0, 0), v(100, 0), v(100, 100)}

	for _, tc := range []struct {
		length   float32
		expected []math.Vector
	}{
		{50, []math.Vector{v(50, 0)}},
		{100, []math.Vector{v(100, 0)}},
		{150, []math.Vector{v(100, 0), v(100, 50)}},
		{500, []math.Vector{v(100, 0), v(100, 100)}},
	} {
		assert.Equal(t, tc.expected, truncatePath(path, tc.length), "truncatePath(%v)", tc.length)
	}

	assert.Equal(t, []math.Vector{v(0, 0)}, truncatePath(path[:1], 10), "a path with no waypoints is where the npc is")
}
