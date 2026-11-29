package navmesh_test

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tileSize = 64

type mapBuilder struct {
	m *maps.TileMap
}

func newMapBuilder(width, height int) *mapBuilder {
	return &mapBuilder{m: maps.NewTileMap(width, height, tileSize)}
}

func (b *mapBuilder) floor(row1, col1, row2, col2 int) *mapBuilder {
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			commands.NewAddFloorMapCommand(b.m, row, col).Execute()
		}
	}
	return b
}

// verticalWall places a wall along the east edge of each tile in the column.
func (b *mapBuilder) verticalWall(row1, row2, col int) *mapBuilder {
	for row := row1; row <= row2; row++ {
		commands.NewAddVerticalWallMapCommand(b.m, row, col).Execute()
	}
	return b
}

// horizontalWall places a wall along the south edge of each tile in the row.
func (b *mapBuilder) horizontalWall(row, col1, col2 int) *mapBuilder {
	for col := col1; col <= col2; col++ {
		commands.NewAddHorizontalWallMapCommand(b.m, row, col).Execute()
	}
	return b
}

func (b *mapBuilder) verticalDoor(row, col int) *mapBuilder {
	commands.NewAddVerticalDoorMapCommand(b.m, row, col).Execute()
	return b
}

func (b *mapBuilder) horizontalDoor(row, col int) *mapBuilder {
	commands.NewAddHorizontalDoorMapCommand(b.m, row, col).Execute()
	return b
}

type rect struct{ minX, minY, maxX, maxY float32 }

func (r rect) containsStrictly(p math.Vector) bool {
	const eps = 0.01
	return r.minX+eps < p.X && p.X < r.maxX-eps && r.minY+eps < p.Y && p.Y < r.maxY-eps
}

func tileRect(row, col int) rect {
	return rect{float32(col * tileSize), float32(row * tileSize), float32((col + 1) * tileSize), float32((row + 1) * tileSize)}
}

// inflatedWall returns the part of a wall's obstacle that is always subtracted from the mesh,
// whatever doors sit at its ends: the wall pushed out by the inset on both sides.
func inflatedWall(wall navmesh.Edge) rect {
	e := float32(navmesh.ObstacleExtents)
	return rect{
		float32(stdmath.Min(float64(wall.From.X), float64(wall.To.X))) - e,
		float32(stdmath.Min(float64(wall.From.Y), float64(wall.To.Y))) - e,
		float32(stdmath.Max(float64(wall.From.X), float64(wall.To.X))) + e,
		float32(stdmath.Max(float64(wall.From.Y), float64(wall.To.Y))) + e,
	}
}

func area(vertices []math.Vector) float64 {
	var sum float64
	for i, a := range vertices {
		b := vertices[(i+1)%len(vertices)]
		sum += float64(a.X)*float64(b.Y) - float64(b.X)*float64(a.Y)
	}
	return stdmath.Abs(sum) / 2
}

func centroid(vertices []math.Vector) math.Vector {
	c := math.Vector{}
	for _, v := range vertices {
		c = c.Add(v)
	}
	return c.Divs(float32(len(vertices)))
}

// samplePoints returns points inside the triangle: its centroid and each vertex pulled
// slightly toward the centroid.
func samplePoints(vertices []math.Vector) []math.Vector {
	c := centroid(vertices)
	points := []math.Vector{c}
	for _, v := range vertices {
		points = append(points, v.Add(c.Sub(v).Muls(0.05)))
	}
	return points
}

func onFloor(m *maps.TileMap, p math.Vector) bool {
	col := int(stdmath.Floor(float64(p.X) / tileSize))
	row := int(stdmath.Floor(float64(p.Y) / tileSize))
	if row < 0 || row >= m.Height() || col < 0 || col >= m.Width() {
		return false
	}
	return m.GetBit(row, col, maps.FLOOR_BIT)
}

// assertMeshInvariants checks properties that should hold for any generated base.
func assertMeshInvariants(t *testing.T, m *maps.TileMap, base *navmesh.Base) {
	t.Helper()

	graph := base.NavigationGraph
	require.NotNil(t, graph)

	roomNodes := 0
	for _, room := range base.Rooms {
		for _, triangle := range room.Bounds {
			roomNodes++
			require.Len(t, triangle.Vertices, 3)
			assert.Greater(t, area(triangle.Vertices), 0.0, "degenerate triangle %v", triangle.Vertices)

			node, ok := graph.Nodes[triangle.ID]
			require.True(t, ok, "triangle %d has no graph node", triangle.ID)
			assert.False(t, node.Door)

			for _, p := range samplePoints(triangle.Vertices) {
				assert.True(t, onFloor(m, p), "triangle %v leaves the floor at %v", triangle.Vertices, p)

				for _, wall := range graph.Obstacles {
					assert.False(t, inflatedWall(wall).containsStrictly(p), "triangle %v overlaps inflated wall %v at %v", triangle.Vertices, wall, p)
				}
			}
		}
	}

	doorNodes := 0
	for _, node := range graph.Nodes {
		if node.Door {
			doorNodes++
		}
	}
	assert.Equal(t, roomNodes+doorNodes, len(graph.Nodes))

	for _, edge := range graph.Edges {
		assert.Contains(t, graph.Nodes, edge.From)
		assert.Contains(t, graph.Nodes, edge.To)
		assert.NotEqual(t, edge.From, edge.To)
	}
}

func doorNodeIDs(graph *navmesh.NavigationGraph) []int {
	var ids []int
	for id, node := range graph.Nodes {
		if node.Door {
			ids = append(ids, id)
		}
	}
	return ids
}

func reachable(graph *navmesh.NavigationGraph, from int) map[int]bool {
	adjacent := map[int][]int{}
	for _, edge := range graph.Edges {
		adjacent[edge.From] = append(adjacent[edge.From], edge.To)
		adjacent[edge.To] = append(adjacent[edge.To], edge.From)
	}

	seen := map[int]bool{from: true}
	queue := []int{from}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, next := range adjacent[id] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return seen
}

func roomOf(base *navmesh.Base, id int) int {
	for i, room := range base.Rooms {
		for _, b := range room.Bounds {
			if b.ID == id {
				return i
			}
		}
	}
	return -1
}

func meshArea(base *navmesh.Base) float64 {
	var total float64
	for _, room := range base.Rooms {
		for _, b := range room.Bounds {
			total += area(b.Vertices)
		}
	}
	return total
}

func TestConstructBaseEmpty(t *testing.T) {
	base := navmesh.Construct(maps.NewTileMap(4, 4, tileSize))
	assert.Empty(t, base.Rooms)
	assert.Empty(t, base.NavigationGraph.Nodes)
	assert.Empty(t, base.NavigationGraph.Edges)
}

func TestConstructBaseOneRoom(t *testing.T) {
	m := newMapBuilder(5, 5).floor(1, 1, 3, 3).m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 1)
	assertMeshInvariants(t, m, base)
	assert.Empty(t, doorNodeIDs(base.NavigationGraph))

	// The mesh is the room shrunk by the inset on every side
	side := float64(3*tileSize - 2*navmesh.ObstacleExtents)
	assert.InDelta(t, side*side, meshArea(base), 1e-2)

	// All of the room's triangles are mutually reachable
	bounds := base.Rooms[0].Bounds
	require.NotEmpty(t, bounds)
	assert.Len(t, reachable(base.NavigationGraph, bounds[0].ID), len(bounds))
}

func TestConstructBaseOneRoomWithWallStub(t *testing.T) {
	// A wall sticking into the room from its north side
	m := newMapBuilder(6, 6).floor(1, 1, 4, 4).verticalWall(1, 2, 2).m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 1)
	assertMeshInvariants(t, m, base)

	bounds := base.Rooms[0].Bounds
	assert.Len(t, reachable(base.NavigationGraph, bounds[0].ID), len(bounds))
}

func TestConstructBaseTwoRoomsJoinedByDoor(t *testing.T) {
	testCases := []struct {
		name  string
		build func() *maps.TileMap
	}{
		{
			name: "vertical door",
			build: func() *maps.TileMap {
				return newMapBuilder(8, 5).floor(1, 1, 3, 6).verticalWall(1, 3, 3).verticalDoor(2, 3).m
			},
		},
		{
			name: "horizontal door",
			build: func() *maps.TileMap {
				return newMapBuilder(5, 8).floor(1, 1, 6, 3).horizontalWall(3, 1, 3).horizontalDoor(3, 2).m
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			m := testCase.build()
			base := navmesh.Construct(m)
			graph := base.NavigationGraph

			// Doors split connected components, so each side is its own room
			require.Len(t, base.Rooms, 2)
			assertMeshInvariants(t, m, base)

			doors := doorNodeIDs(graph)
			require.Len(t, doors, 1)

			// The door node is linked to triangles of both rooms, at a point on the door bound
			linkedRooms := map[int]bool{}
			for _, edge := range graph.Edges {
				if edge.From == doors[0] {
					linkedRooms[roomOf(base, edge.To)] = true
					assert.Equal(t, edge.Crossing.From, edge.Crossing.To)
				}
			}
			assert.Equal(t, map[int]bool{0: true, 1: true}, linkedRooms)

			// Every node is reachable from every other through the door
			assert.Len(t, reachable(graph, doors[0]), len(graph.Nodes))
		})
	}
}

func TestConstructBaseTwoRoomsWithoutDoor(t *testing.T) {
	m := newMapBuilder(8, 5).floor(1, 1, 3, 6).verticalWall(1, 3, 3).m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 2)
	assertMeshInvariants(t, m, base)
	assert.Empty(t, doorNodeIDs(base.NavigationGraph))

	start := base.Rooms[0].Bounds[0].ID
	seen := reachable(base.NavigationGraph, start)
	assert.Len(t, seen, len(base.Rooms[0].Bounds))
	for _, b := range base.Rooms[1].Bounds {
		assert.False(t, seen[b.ID], "room 1 reachable from room 0 without a door")
	}
}

func TestConstructBaseWideDoorway(t *testing.T) {
	// Two doors side by side form one doorway with a single node
	m := newMapBuilder(8, 6).floor(1, 1, 4, 6).verticalWall(1, 4, 3).verticalDoor(2, 3).verticalDoor(3, 3).m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 2)
	assertMeshInvariants(t, m, base)

	doors := doorNodeIDs(base.NavigationGraph)
	require.Len(t, doors, 1)

	// The node is centered on the doorway between the two doors
	center := base.NavigationGraph.Nodes[doors[0]].Center
	assert.InDelta(t, 4*tileSize, center.X, 1e-3)
	assert.InDelta(t, 3*tileSize, center.Y, 1e-3)

	assert.Len(t, reachable(base.NavigationGraph, doors[0]), len(base.NavigationGraph.Nodes))
}

func TestConstructBaseOneTileCorridor(t *testing.T) {
	testCases := []struct {
		name       string
		build      func() *maps.TileMap
		horizontal bool
	}{
		{"vertical", func() *maps.TileMap { return newMapBuilder(3, 7).floor(1, 1, 5, 1).m }, false},
		{"horizontal", func() *maps.TileMap { return newMapBuilder(7, 3).floor(1, 1, 1, 5).m }, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			m := testCase.build()
			base := navmesh.Construct(m)

			require.Len(t, base.Rooms, 1)
			assertMeshInvariants(t, m, base)

			e := float32(navmesh.ObstacleExtents)
			lo, hi := float32(tileSize)+e, float32(2*tileSize)-e

			// The navigable strip runs down the middle of the corridor
			for _, triangle := range base.Rooms[0].Bounds {
				for _, vertex := range triangle.Vertices {
					across := vertex.X
					if testCase.horizontal {
						across = vertex.Y
					}
					assert.GreaterOrEqual(t, across, lo-1e-3)
					assert.LessOrEqual(t, across, hi+1e-3)
				}
			}

			width := float64(tileSize - 2*navmesh.ObstacleExtents)
			length := float64(5*tileSize - 2*navmesh.ObstacleExtents)
			assert.InDelta(t, width*length, meshArea(base), 1e-2)

			bounds := base.Rooms[0].Bounds
			assert.Len(t, reachable(base.NavigationGraph, bounds[0].ID), len(bounds))
		})
	}
}

func TestConstructBaseCorridorBetweenRooms(t *testing.T) {
	// Two rooms joined by a one-tile corridor with a door at each end
	m := newMapBuilder(5, 11).
		floor(1, 1, 3, 3).
		floor(4, 2, 6, 2).
		floor(7, 1, 9, 3).
		horizontalWall(3, 1, 3).
		horizontalDoor(3, 2).
		horizontalWall(6, 1, 3).
		horizontalDoor(6, 2).
		m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 3)
	assertMeshInvariants(t, m, base)

	doors := doorNodeIDs(base.NavigationGraph)
	require.Len(t, doors, 2)
	assert.Len(t, reachable(base.NavigationGraph, doors[0]), len(base.NavigationGraph.Nodes))
}

func TestConstructBaseFixture(t *testing.T) {
	m := newMapBuilder(6, 6).floor(1, 1, 4, 4).m
	commands.NewAddFixtureMapCommand(m, 2, 2, maps.Fixtures[maps.FIXTURE_BENCH]).Execute()

	fixture, ok := m.GetFixture(2, 2)
	require.True(t, ok)

	base := navmesh.Construct(m)
	require.Len(t, base.Rooms, 1, "tiles under the fixture are left out of the mesh")
	assertMeshInvariants(t, m, base)

	under := rect{
		float32(2 * tileSize), float32(2 * tileSize),
		float32((2 + fixture.TileWidth) * tileSize), float32((2 + fixture.TileHeight) * tileSize),
	}
	for _, triangle := range base.Rooms[0].Bounds {
		for _, p := range samplePoints(triangle.Vertices) {
			assert.False(t, under.containsStrictly(p), "triangle %v overlaps the fixture", triangle.Vertices)
		}
	}

	bounds := base.Rooms[0].Bounds
	assert.Len(t, reachable(base.NavigationGraph, bounds[0].ID), len(bounds))
}

func TestTileRectHelper(t *testing.T) {
	// Sanity check of the helpers the invariants rely on
	r := tileRect(1, 2)
	assert.True(t, r.containsStrictly(math.Vector{X: 160, Y: 96}))
	assert.False(t, r.containsStrictly(math.Vector{X: 128, Y: 96}))
}

func TestConstructBaseFreeStandingWall(t *testing.T) {
	// A one-tile wall in the middle of a room touches no other wall, so its inflated
	// obstacle punches a hole in the room's polygon.
	m := newMapBuilder(7, 7).floor(1, 1, 5, 5).verticalWall(3, 3, 2).m
	base := navmesh.Construct(m)

	require.Len(t, base.Rooms, 1)
	assertMeshInvariants(t, m, base)
}

func TestConstructBaseIsRepeatable(t *testing.T) {
	build := func() *navmesh.Base {
		return navmesh.Construct(newMapBuilder(12, 8).
			floor(1, 1, 5, 4).
			floor(1, 5, 5, 9).
			floor(6, 2, 6, 2).
			verticalWall(1, 5, 4).
			verticalDoor(3, 4).
			horizontalWall(5, 1, 4).
			horizontalDoor(5, 2).
			m)
	}

	first := build()
	for i := 0; i < 10; i++ {
		again := build()
		require.Equal(t, first.Rooms, again.Rooms)
		require.Equal(t, first.NavigationGraph.Edges, again.NavigationGraph.Edges)
		require.Equal(t, first.NavigationGraph.Nodes, again.NavigationGraph.Nodes)
	}
}

func TestConstructBaseNumbersTrianglesThenDoors(t *testing.T) {
	base := navmesh.Construct(newMapBuilder(12, 8).
		floor(1, 1, 5, 4).
		floor(1, 5, 5, 9).
		verticalWall(1, 5, 4).
		verticalDoor(3, 4).
		m)

	next := 1
	for _, room := range base.Rooms {
		for _, bound := range room.Bounds {
			assert.Equal(t, next, bound.ID)
			next++
		}
	}

	doors := doorNodeIDs(base.NavigationGraph)
	require.Len(t, doors, 1)
	assert.Equal(t, next, doors[0])
	assert.Len(t, base.NavigationGraph.Nodes, next)
}
