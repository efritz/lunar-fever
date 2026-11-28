package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The mesh needs nothing but a base: no entities, components or systems.
func testNavMesh() *navMesh {
	return newNavMesh(maps.ConstructBase(NewSimulationTestMap()))
}

func TestNavMeshOfEmptyBase(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4, maps.TileSize)
	mesh := newNavMesh(maps.ConstructBase(tileMap))

	assert.Empty(t, mesh.triangles)
	assert.Empty(t, mesh.doors)

	_, ok := mesh.closestPoint(v(10, 10))
	assert.False(t, ok)

	_, _, ok = mesh.plan(v(10, 10), v(20, 20), nil)
	assert.False(t, ok)

	_, ok = mesh.walk(v(10, 10), v(20, 20), nil)
	assert.False(t, ok)

	assert.Empty(t, mesh.within(v(10, 10), 1000, nil))
}

func TestNavMeshCollectsTrianglesAndDoors(t *testing.T) {
	base := maps.ConstructBase(NewSimulationTestMap())
	mesh := newNavMesh(base)

	triangles, doors := 0, 0
	for _, node := range base.NavigationGraph.Nodes {
		if node.Door {
			doors++
		} else {
			triangles++
		}
	}

	assert.Len(t, mesh.triangles, triangles)
	require.Len(t, mesh.doors, doors)
	assert.NotZero(t, doors)

	for i := 1; i < len(mesh.doors); i++ {
		assert.Less(t, mesh.doors[i-1].Bound.ID, mesh.doors[i].Bound.ID, "doors are in order of id")
	}
}

func TestNavMeshWalk(t *testing.T) {
	mesh := testNavMesh()

	t.Run("straight across a room", func(t *testing.T) {
		from, to := tileCenter(1, 6), tileCenter(1, 10)
		length, ok := mesh.walk(from, to, nil)
		require.True(t, ok)
		assert.InDelta(t, to.Sub(from).Len(), length, 1e-2)
	})

	t.Run("around a corner is further than the straight line", func(t *testing.T) {
		from, to := tileCenter(4, 8), tileCenter(10, 4)
		length, ok := mesh.walk(from, to, nil)
		require.True(t, ok)
		assert.Greater(t, length, to.Sub(from).Len()+10)
	})

	t.Run("to itself", func(t *testing.T) {
		length, ok := mesh.walk(tileCenter(2, 2), tileCenter(2, 2), nil)
		require.True(t, ok)
		assert.InDelta(t, 0, length, 1e-3)
	})

	t.Run("to the sealed closet", func(t *testing.T) {
		_, ok := mesh.walk(tileCenter(9, 4), tileCenter(11, 1), nil)
		assert.False(t, ok)
	})

	t.Run("to a point the mesh does not reach", func(t *testing.T) {
		// There is a way to the nearest point of the mesh, but that is not the point asked for
		_, _, planned := mesh.plan(tileCenter(10, 5), v(760, 420), nil)
		require.True(t, planned)

		_, ok := mesh.walk(tileCenter(10, 5), v(760, 420), nil)
		assert.False(t, ok)
	})

	t.Run("around a blocked spot", func(t *testing.T) {
		from, to := tileCenter(4, 8), tileCenter(10, 8)
		direct, ok := mesh.walk(from, to, nil)
		require.True(t, ok)

		// With the straight corridor blocked the only way is through the one with the bend
		blocked := []blockedSpot{{position: tileCenter(7, 8), reach: avoidanceRadius}}
		detour, ok := mesh.walk(from, to, blocked)
		require.True(t, ok)
		assert.Greater(t, detour, direct+maps.TileSize)
	})
}

func TestNavMeshClosestPoint(t *testing.T) {
	mesh := testNavMesh()

	inside := tileCenter(3, 3)
	closest, ok := mesh.closestPoint(inside)
	require.True(t, ok)
	assertVectorNear(t, inside, closest, 1e-3)

	// A point outside the base is brought in to the edge of the mesh, clear of the wall
	outside := v(-100, tileCenter(3, 3).Y)
	closest, ok = mesh.closestPoint(outside)
	require.True(t, ok)
	assert.True(t, onMesh(mesh.triangles, closest))
	assert.InDelta(t, outside.Y, closest.Y, 1e-3)
	assert.Greater(t, closest.X, maps.TileSize+maps.AgentRadius, "an agent standing there does not touch the wall")
	assert.Less(t, closest.X, float32(1.5*maps.TileSize))
}

func TestNavMeshWithin(t *testing.T) {
	mesh := testNavMesh()
	point := tileCenter(3, 3)

	near := mesh.within(point, avoidanceLookahead, nil)
	far := mesh.within(point, 10*maps.TileSize, nil)
	require.NotEmpty(t, near)
	assert.Greater(t, len(far), len(near))
	assert.LessOrEqual(t, len(far), len(mesh.triangles))

	for _, triangle := range near {
		assert.LessOrEqual(t, pointToTriangleDistance(point, triangle.Vertices[0], triangle.Vertices[1], triangle.Vertices[2]), avoidanceLookahead)
	}

	// The triangles are appended to the slice given, which is reused when it has the room
	scratch := make([]maps.Bound, 0, len(mesh.triangles))
	again := mesh.within(point, avoidanceLookahead, scratch)
	assert.Equal(t, near, again)
	assert.Same(t, &scratch[:1][0], &again[0])

	assert.Empty(t, mesh.within(v(-1000, -1000), avoidanceLookahead, nil))
}

func TestOnMeshAndRoomy(t *testing.T) {
	mesh := testNavMesh()
	triangles := mesh.triangles

	room, corridor, wall := tileCenter(3, 3), tileCenter(7, 8), v(maps.TileSize+2, tileCenter(3, 3).Y)

	assert.True(t, onMesh(triangles, room))
	assert.True(t, onMesh(triangles, corridor))
	assert.False(t, onMesh(triangles, wall), "the mesh is inset from walls")
	assert.False(t, onMesh(triangles, tileCenter(0, 0)), "outside the base")
	assert.False(t, onMesh(nil, room))

	assert.True(t, roomy(triangles, room))
	assert.False(t, roomy(triangles, corridor), "a one-tile corridor has no room to stand aside in")
}
