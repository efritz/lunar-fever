package navmesh

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The mesh needs nothing but a base: no entities, components or systems.
func testMesh() *Mesh {
	return NewMesh(Construct(maps.NewTestMap()))
}

func TestNavMeshOfEmptyBase(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	mesh := NewMesh(Construct(tileMap))

	assert.Empty(t, mesh.triangles)
	assert.Empty(t, mesh.doors)

	_, ok := mesh.ClosestPoint(v(10, 10))
	assert.False(t, ok)

	_, _, ok = mesh.Plan(v(10, 10), v(20, 20), nil)
	assert.False(t, ok)

	_, ok = mesh.Walk(v(10, 10), v(20, 20), nil)
	assert.False(t, ok)

	assert.Empty(t, mesh.Within(v(10, 10), 1000, nil))
}

func TestNavMeshCollectsTrianglesAndDoors(t *testing.T) {
	base := Construct(maps.NewTestMap())
	mesh := NewMesh(base)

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
	mesh := testMesh()

	t.Run("straight across a room", func(t *testing.T) {
		from, to := maps.TileCenter(1, 6), maps.TileCenter(1, 10)
		length, ok := mesh.Walk(from, to, nil)
		require.True(t, ok)
		assert.InDelta(t, to.Sub(from).Len(), length, 1e-2)
	})

	t.Run("around a corner is further than the straight line", func(t *testing.T) {
		from, to := maps.TileCenter(4, 8), maps.TileCenter(10, 4)
		length, ok := mesh.Walk(from, to, nil)
		require.True(t, ok)
		assert.Greater(t, length, to.Sub(from).Len()+10)
	})

	t.Run("to itself", func(t *testing.T) {
		length, ok := mesh.Walk(maps.TileCenter(2, 2), maps.TileCenter(2, 2), nil)
		require.True(t, ok)
		assert.InDelta(t, 0, length, 1e-3)
	})

	t.Run("to the sealed closet", func(t *testing.T) {
		_, ok := mesh.Walk(maps.TileCenter(9, 4), maps.TileCenter(11, 1), nil)
		assert.False(t, ok)
	})

	t.Run("to a point the mesh does not reach", func(t *testing.T) {
		// There is a way to the nearest point of the mesh, but that is not the point asked for
		_, _, planned := mesh.Plan(maps.TileCenter(10, 5), v(760, 420), nil)
		require.True(t, planned)

		_, ok := mesh.Walk(maps.TileCenter(10, 5), v(760, 420), nil)
		assert.False(t, ok)
	})

	t.Run("around a blocked spot", func(t *testing.T) {
		from, to := maps.TileCenter(4, 8), maps.TileCenter(10, 8)
		direct, ok := mesh.Walk(from, to, nil)
		require.True(t, ok)

		// With the straight corridor blocked the only way is through the one with the bend
		blocked := []Obstruction{{Position: maps.TileCenter(7, 8), Reach: 2*constants.AgentRadius + 4}}
		detour, ok := mesh.Walk(from, to, blocked)
		require.True(t, ok)
		assert.Greater(t, detour, direct+constants.TileSize)
	})
}

func TestNavMeshClosestPoint(t *testing.T) {
	mesh := testMesh()

	inside := maps.TileCenter(3, 3)
	closest, ok := mesh.ClosestPoint(inside)
	require.True(t, ok)
	mathtest.AssertVectorNear(t, inside, closest, 1e-3)

	// A point outside the base is brought in to the edge of the mesh, clear of the wall
	outside := v(-100, maps.TileCenter(3, 3).Y)
	closest, ok = mesh.ClosestPoint(outside)
	require.True(t, ok)
	assert.True(t, OnMesh(mesh.triangles, closest))
	assert.InDelta(t, outside.Y, closest.Y, 1e-3)
	assert.Greater(t, closest.X, constants.TileSize+constants.AgentRadius, "an agent standing there does not touch the wall")
	assert.Less(t, closest.X, float32(1.5*constants.TileSize))
}

// distanceToAll is what Mesh.Distance replaces: the distance to every node of the graph.
func distanceToAll(graph *NavigationGraph, point math.Vector) float32 {
	distance := float32(-1)
	for _, node := range graph.Nodes {
		var d float32
		if len(node.Bound.Vertices) == 3 {
			d = node.Bound.DistanceTo(point)
		} else {
			d = math.BoundsOf(node.Bound.Vertices...).DistanceTo(point)
		}

		if distance < 0 || d < distance {
			distance = d
		}
	}

	return distance
}

func TestNavMeshDistanceIsThatToTheNearestNodeOfTheGraph(t *testing.T) {
	for name, mesh := range gridTestMeshes(t) {
		t.Run(name, func(t *testing.T) {
			for _, point := range gridTestPoints(mesh.triangles) {
				require.Equal(t, distanceToAll(mesh.graph, point), mesh.Distance(point), "distance to %v", point)
			}

			// In a doorway, which no triangle covers.
			for _, door := range mesh.doors {
				assert.Zero(t, mesh.Distance(door.Center))
			}
		})
	}

	assert.Equal(t, float32(-1), NewMesh(Construct(maps.NewTileMap(4, 4))).Distance(v(10, 10)))
}

func TestNavMeshWithin(t *testing.T) {
	mesh := testMesh()
	point := maps.TileCenter(3, 3)

	near := mesh.Within(point, float32(24), nil)
	far := mesh.Within(point, 10*constants.TileSize, nil)
	require.NotEmpty(t, near)
	assert.Greater(t, len(far), len(near))
	assert.LessOrEqual(t, len(far), len(mesh.triangles))

	for _, triangle := range near {
		assert.LessOrEqual(t, triangle.DistanceTo(point), float32(24))
	}

	// The triangles are appended to the slice given, which is reused when it has the room
	scratch := make([]Bound, 0, len(mesh.triangles))
	again := mesh.Within(point, float32(24), scratch)
	assert.Equal(t, near, again)
	assert.Same(t, &scratch[:1][0], &again[0])

	assert.Empty(t, mesh.Within(v(-1000, -1000), float32(24), nil))
}

func TestOnMeshAndRoomy(t *testing.T) {
	mesh := testMesh()
	triangles := mesh.triangles

	room, corridor, wall := maps.TileCenter(3, 3), maps.TileCenter(7, 8), v(constants.TileSize+2, maps.TileCenter(3, 3).Y)

	assert.True(t, OnMesh(triangles, room))
	assert.True(t, OnMesh(triangles, corridor))
	assert.False(t, OnMesh(triangles, wall), "the mesh is inset from walls")
	assert.False(t, OnMesh(triangles, maps.TileCenter(0, 0)), "outside the base")
	assert.False(t, OnMesh(nil, room))

	assert.True(t, Roomy(triangles, room))
	assert.False(t, Roomy(triangles, corridor), "a one-tile corridor has no room to stand aside in")
}

func TestMeshPlan(t *testing.T) {
	mesh := testMesh()

	// offMesh returns how far a point is from the mesh
	offMesh := func(point math.Vector) float32 {
		closest, ok := mesh.ClosestPoint(point)
		require.True(t, ok)
		return closest.Sub(point).Len()
	}

	t.Run("across the base", func(t *testing.T) {
		target := maps.TileCenter(12, 10)
		waypoints, route, ok := mesh.Plan(maps.TileCenter(1, 1), target, nil)
		require.True(t, ok)
		require.NotEmpty(t, waypoints)
		assert.NotEmpty(t, route)
		mathtest.AssertVectorNear(t, target, waypoints[len(waypoints)-1], 1e-3)

		for _, waypoint := range waypoints {
			assert.LessOrEqual(t, offMesh(waypoint), float32(1), "waypoint %v is on the mesh", waypoint)
		}
	})

	t.Run("to the sealed closet", func(t *testing.T) {
		_, _, ok := mesh.Plan(maps.TileCenter(9, 4), maps.TileCenter(11, 1), nil)
		assert.False(t, ok)
	})

	t.Run("to a point outside the base", func(t *testing.T) {
		target := v(760, 420)
		waypoints, _, ok := mesh.Plan(maps.TileCenter(10, 5), target, nil)
		require.True(t, ok)

		closest, ok := mesh.ClosestPoint(target)
		require.True(t, ok)
		mathtest.AssertVectorNear(t, closest, waypoints[len(waypoints)-1], 1e-3)
		assert.LessOrEqual(t, offMesh(closest), float32(1))
	})

	t.Run("within one room", func(t *testing.T) {
		waypoints, _, ok := mesh.Plan(maps.TileCenter(1, 6), maps.TileCenter(1, 10), nil)
		require.True(t, ok)
		assert.Len(t, waypoints, 1, "a straight walk needs no corners")
	})
}

func TestMeshPlanWhere(t *testing.T) {
	mesh := testMesh()
	from, to := maps.TileCenter(1, 1), maps.TileCenter(1, 10)

	direct, _, ok := mesh.Plan(from, to, nil)
	require.True(t, ok)

	// The door between rooms A and B, on the east edge of the tile at (3, 5).
	door := -1
	for _, node := range mesh.doors {
		if node.Center.Sub(v(6*64, 3*64+32)).Len() < 8 {
			door = node.Bound.ID
		}
	}
	require.GreaterOrEqual(t, door, 0)

	t.Run("goes round what it may not enter", func(t *testing.T) {
		round, route, ok := mesh.PlanWhere(from, to, nil, func(node int) bool { return node != door })
		require.True(t, ok)
		assert.NotContains(t, route, door)
		assert.Greater(t, math.PathLength(from, round), 2*math.PathLength(from, direct), "by the corridors and room C")
		mathtest.AssertVectorNear(t, to, round[len(round)-1], 1e-3)
	})

	t.Run("finds no way where every way is barred", func(t *testing.T) {
		_, _, ok := mesh.PlanWhere(from, to, nil, func(node int) bool { return !mesh.graph.Nodes[node].Door })
		assert.False(t, ok)
	})

	t.Run("finds no way to where it may not enter", func(t *testing.T) {
		inRoomA := func(node int) bool {
			center := mesh.graph.Nodes[node].Center
			return center.X < 6*64 && center.Y < 6*64
		}

		_, _, ok := mesh.PlanWhere(from, to, nil, inRoomA)
		assert.False(t, ok)

		_, _, ok = mesh.PlanWhere(from, maps.TileCenter(5, 5), nil, inRoomA)
		assert.True(t, ok)
	})

	t.Run("lets a body out of where it may not be", func(t *testing.T) {
		notRoomA := func(node int) bool {
			center := mesh.graph.Nodes[node].Center
			return center.X > 6*64 || center.Y > 6*64 || mesh.graph.Nodes[node].Door
		}

		waypoints, _, ok := mesh.PlanWhere(maps.TileCenter(3, 5), to, nil, notRoomA)
		require.True(t, ok)
		mathtest.AssertVectorNear(t, to, waypoints[len(waypoints)-1], 1e-3)
	})
}

func TestIslands(t *testing.T) {
	mesh := testMesh()

	// The sealed closet of the test map is the only part cut off from the rest.
	closet, rest := map[int]int{}, map[int]int{}
	for id, node := range mesh.graph.Nodes {
		if node.Center.X < 2*64 && node.Center.Y > 11*64 {
			closet[mesh.islands[id]]++
		} else {
			rest[mesh.islands[id]]++
		}
	}

	require.Len(t, closet, 1)
	require.Len(t, rest, 1)
	for island := range closet {
		assert.NotContains(t, rest, island)
	}
}

func TestMeshFollowInto(t *testing.T) {
	mesh := testMesh()

	from, target := maps.TileCenter(1, 1), maps.TileCenter(12, 10)
	planned, route, ok := mesh.Plan(from, target, nil)
	require.True(t, ok)
	require.Greater(t, len(planned), 1, "the way across the base turns a corner")

	_, end, ok := mesh.End(target)
	require.True(t, ok)

	// Over whatever the slice held, and the same as a slice of its own would get.
	held := []math.Vector{v(1, 2), v(3, 4), v(5, 6), v(7, 8), v(9, 10), v(11, 12), v(13, 14), v(15, 16)}
	waypoints := mesh.FollowInto(held, route, from, end)
	assert.Equal(t, planned, waypoints)
	assert.Equal(t, mesh.Follow(route, from, end), waypoints)

	// A way that was straightened between two others is not left in what the mesh keeps.
	other, otherRoute, ok := mesh.Plan(maps.TileCenter(1, 6), maps.TileCenter(1, 10), nil)
	require.True(t, ok)
	assert.Len(t, other, 1)
	assert.NotEmpty(t, otherRoute)
	assert.Equal(t, planned, mesh.FollowInto(waypoints, route, from, end))

	allocs := testing.AllocsPerRun(100, func() { waypoints = mesh.FollowInto(waypoints, route, from, end) })
	assert.Zero(t, allocs, "following nodes into a slice with room for the way allocates nothing")
}
