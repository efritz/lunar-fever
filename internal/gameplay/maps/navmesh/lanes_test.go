package navmesh

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nodeAt returns the id of the triangle of the navigation graph containing a point.
func nodeAt(t *testing.T, graph *NavigationGraph, point math.Vector) int {
	t.Helper()

	for id, node := range graph.Nodes {
		if !node.Door && len(node.Bound.Vertices) == 3 && node.Bound.DistanceTo(point) == 0 {
			return id
		}
	}

	require.Failf(t, "no triangle", "no triangle contains %v", point)
	return 0
}

func TestNewLaneMap(t *testing.T) {
	base := Construct(maps.NewTestMap())
	lanes := NewLaneMap(NewMesh(base))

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
		lane, ok := lanes.laneOf[nodeAt(t, base.NavigationGraph, maps.TileCenter(row, 8))]
		require.True(t, ok, "corridor tile at row %d is a lane", row)
		corridor[lane] = struct{}{}
	}
	assert.Len(t, corridor, 1)

	// The middle of a room is not
	for _, point := range []math.Vector{maps.TileCenter(3, 8), maps.TileCenter(3, 2), maps.TileCenter(11, 8)} {
		_, ok := lanes.laneOf[nodeAt(t, base.NavigationGraph, point)]
		assert.False(t, ok, "%v is not in a lane", point)
	}
}

func TestPointInAxisAlignedBound(t *testing.T) {
	square := []math.Vector{v(0, 0), v(10, 0), v(10, 10), v(0, 10)}

	assert.True(t, pointInAxisAlignedBound(v(5, 5), square))
	assert.True(t, pointInAxisAlignedBound(v(0, 10), square), "corners are inside")
	assert.False(t, pointInAxisAlignedBound(v(-1, 5), square))
	assert.False(t, pointInAxisAlignedBound(v(5, 11), square))
}

func TestTriarea2(t *testing.T) {
	assert.Equal(t, float32(0), triarea2(v(0, 0), v(1, 1), v(2, 2)), "collinear")
	assert.Equal(t, float32(-triarea2(v(0, 0), v(10, 0), v(0, 10))), triarea2(v(0, 0), v(0, 10), v(10, 0)), "swapping points flips the sign")
	assert.InDelta(t, 200, stdmath.Abs(float64(triarea2(v(0, 0), v(10, 0), v(0, 20)))), 1e-4)
}

func TestLaneMapNext(t *testing.T) {
	mesh := testMesh()

	_, route, ok := mesh.Plan(maps.TileCenter(4, 8), maps.TileCenter(10, 8), nil)
	require.True(t, ok)

	lanes := NewLaneMap(mesh)
	crossing, ok := lanes.Next(route)
	require.True(t, ok, "the path from room B to room C goes through the door and corridor")
	assert.False(t, crossing.Inside)
	require.NotEmpty(t, crossing.Legs)
	assert.True(t, crossing.Legs[0].Enters)
	assert.True(t, crossing.Legs[len(crossing.Legs)-1].Leaves)

	// A route within a room passes through no lanes
	_, route, ok = mesh.Plan(maps.TileCenter(1, 6), maps.TileCenter(1, 10), nil)
	require.True(t, ok)
	_, ok = lanes.Next(route)
	assert.False(t, ok)
}
