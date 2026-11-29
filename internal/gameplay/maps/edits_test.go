package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
)

// room returns a map with floor on every tile from (row1, col1) to (row2, col2).
func room(width, height, row1, col1, row2, col2 int) *maps.TileMap {
	m := maps.NewTileMap(width, height, constants.TileSize)
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			m.AddFloor(row, col)
		}
	}

	return m
}

func TestAddFloorWallsOffTheOutside(t *testing.T) {
	m := room(5, 5, 2, 2, 2, 3)

	// The two tiles are open to each other and walled everywhere else
	assert.True(t, m.GetAllBits(2, 2, maps.FLOOR_BIT, maps.INTERIOR_WALL_N_BIT, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_W_BIT))
	assert.True(t, m.GetAllBits(2, 3, maps.FLOOR_BIT, maps.INTERIOR_WALL_N_BIT, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_E_BIT))
	assert.False(t, m.GetBit(2, 2, maps.INTERIOR_WALL_E_BIT))
	assert.False(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))

	// Nothing is written to the tiles around them
	assert.Zero(t, m.GetBits(1, 2))
	assert.Zero(t, m.GetBits(2, 1))
}

func TestAddFloorAtTheEdgeOfTheMap(t *testing.T) {
	m := maps.NewTileMap(2, 2, constants.TileSize)
	m.AddFloor(0, 0)

	assert.True(t, m.GetAllBits(0, 0, maps.FLOOR_BIT, maps.INTERIOR_WALL_N_BIT, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_E_BIT, maps.INTERIOR_WALL_W_BIT))
	assert.Zero(t, m.GetBits(0, 1))
	assert.Zero(t, m.GetBits(1, 0))
}

func TestRemoveFloorIsTheReverseOfAddFloor(t *testing.T) {
	m := room(5, 5, 1, 1, 3, 3)
	before := room(5, 5, 1, 1, 3, 3)

	m.RemoveFloor(2, 2)
	assert.Zero(t, m.GetBits(2, 2))
	assert.True(t, m.GetBit(1, 2, maps.INTERIOR_WALL_S_BIT))
	assert.True(t, m.GetBit(3, 2, maps.INTERIOR_WALL_N_BIT))
	assert.True(t, m.GetBit(2, 1, maps.INTERIOR_WALL_E_BIT))
	assert.True(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))

	m.AddFloor(2, 2)
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			assert.Equal(t, before.GetBits(row, col), m.GetBits(row, col), "tile (%d, %d)", row, col)
		}
	}
}

func TestRemoveFloorTakesItsDoorsWithIt(t *testing.T) {
	m := room(5, 5, 1, 1, 3, 3)
	m.SetEdge(2, 2, maps.SouthEdge, maps.EdgeDoor)
	m.SetEdge(2, 1, maps.EastEdge, maps.EdgeDoor)

	m.RemoveFloor(2, 2)
	assert.Zero(t, m.GetBits(2, 2))
	assert.False(t, m.GetBit(3, 2, maps.DOOR_N_BIT))
	assert.False(t, m.GetBit(2, 1, maps.DOOR_E_BIT))
	assert.True(t, m.GetBit(3, 2, maps.INTERIOR_WALL_N_BIT))
	assert.True(t, m.GetBit(2, 1, maps.INTERIOR_WALL_E_BIT))
}

func TestSetEdge(t *testing.T) {
	for _, tc := range []struct {
		name             string
		edge             maps.TileEdge
		nRow, nCol       int
		wall, facingWall maps.TileBitIndex
		door, facingDoor maps.TileBitIndex
	}{
		{"south", maps.SouthEdge, 3, 2, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_N_BIT, maps.DOOR_S_BIT, maps.DOOR_N_BIT},
		{"east", maps.EastEdge, 2, 3, maps.INTERIOR_WALL_E_BIT, maps.INTERIOR_WALL_W_BIT, maps.DOOR_E_BIT, maps.DOOR_W_BIT},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := room(6, 6, 1, 1, 4, 4)

			nRow, nCol := tc.edge.Neighbor(2, 2)
			assert.Equal(t, tc.nRow, nRow)
			assert.Equal(t, tc.nCol, nCol)

			state := func() (wall, facingWall, door, facingDoor bool) {
				return m.GetBit(2, 2, tc.wall), m.GetBit(nRow, nCol, tc.facingWall), m.GetBit(2, 2, tc.door), m.GetBit(nRow, nCol, tc.facingDoor)
			}
			assertState := func(wall, door bool) {
				t.Helper()
				w, fw, d, fd := state()
				assert.Equal(t, []bool{wall, wall, door, door}, []bool{w, fw, d, fd})
			}

			assertState(false, false)
			assert.True(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeOpen))
			assert.False(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeWall))
			assert.False(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeDoor))

			m.SetEdge(2, 2, tc.edge, maps.EdgeWall)
			assertState(true, false)
			assert.True(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeWall))
			assert.False(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeOpen))

			m.SetEdge(2, 2, tc.edge, maps.EdgeDoor)
			assertState(false, true)
			assert.True(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeDoor))
			assert.False(t, m.EdgeIs(2, 2, tc.edge, maps.EdgeWall))

			// Opening an edge takes away a door as well as a wall, on either axis
			m.SetEdge(2, 2, tc.edge, maps.EdgeOpen)
			assertState(false, false)

			// The other edge of the tile is left alone throughout
			other := maps.SouthEdge
			if tc.edge == maps.SouthEdge {
				other = maps.EastEdge
			}
			assert.True(t, m.EdgeIs(2, 2, other, maps.EdgeOpen))
		})
	}
}

func TestEdgeIsNeedsFloorOnBothSides(t *testing.T) {
	m := room(5, 5, 2, 2, 2, 2)

	for _, edge := range []maps.TileEdge{maps.SouthEdge, maps.EastEdge} {
		for _, kind := range []maps.EdgeKind{maps.EdgeOpen, maps.EdgeWall, maps.EdgeDoor} {
			assert.False(t, m.EdgeIs(2, 2, edge, kind), "the far side is not floor")
			assert.False(t, m.EdgeIs(0, 0, edge, kind), "neither side is floor")
			assert.False(t, m.EdgeIs(4, 4, edge, kind), "the far side is off the map")
		}
	}
}

// An edge with a wall recorded on one side only is not open, and is not a wall either.
func TestEdgeIsWithAOneSidedWall(t *testing.T) {
	m := room(5, 5, 2, 2, 3, 2)
	m.SetBit(2, 2, maps.INTERIOR_WALL_S_BIT)

	assert.False(t, m.EdgeIs(2, 2, maps.SouthEdge, maps.EdgeOpen))
	assert.False(t, m.EdgeIs(2, 2, maps.SouthEdge, maps.EdgeWall))
}

func TestPlaceAndRemoveFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FIXTURE_BENCH]
	m := room(8, 8, 1, 1, 6, 6)
	before := room(8, 8, 1, 1, 6, 6)

	m.PlaceFixture(3, 3, bench)

	fixture, ok := m.GetFixture(3, 3)
	assert.True(t, ok)
	assert.Equal(t, bench, fixture)

	// The fixture is walled off from the floor around it, on both sides of each edge
	assert.True(t, m.GetBit(3, 3, maps.FIXTURE_WALL_N_BIT))
	assert.True(t, m.GetBit(2, 3, maps.FIXTURE_WALL_S_BIT))
	assert.True(t, m.GetBit(3, 3, maps.FIXTURE_WALL_W_BIT))
	assert.True(t, m.GetBit(3, 2, maps.FIXTURE_WALL_E_BIT))

	lastRow, lastCol := 3+bench.TileHeight-1, 3+bench.TileWidth-1
	assert.True(t, m.GetBit(lastRow, lastCol, maps.FIXTURE_WALL_S_BIT))
	assert.True(t, m.GetBit(lastRow+1, lastCol, maps.FIXTURE_WALL_N_BIT))
	assert.True(t, m.GetBit(lastRow, lastCol, maps.FIXTURE_WALL_E_BIT))
	assert.True(t, m.GetBit(lastRow, lastCol+1, maps.FIXTURE_WALL_W_BIT))

	m.RemoveFixture(3, 3)
	_, ok = m.GetFixture(3, 3)
	assert.False(t, ok)
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			assert.Equal(t, before.GetBits(row, col), m.GetBits(row, col), "tile (%d, %d)", row, col)
		}
	}
}

func TestPlaceFixtureAgainstTheEdgeOfTheFloor(t *testing.T) {
	bench := maps.Fixtures[maps.FIXTURE_BENCH]
	m := room(8, 8, 1, 1, 6, 6)

	// Nothing beyond the floor is walled, and nothing is written off the map
	m.PlaceFixture(1, 1, bench)
	assert.False(t, m.GetBit(1, 1, maps.FIXTURE_WALL_N_BIT))
	assert.False(t, m.GetBit(1, 1, maps.FIXTURE_WALL_W_BIT))
	assert.Zero(t, m.GetBits(0, 1))
	assert.Zero(t, m.GetBits(1, 0))
}

func TestRemoveFixtureWhereThereIsNone(t *testing.T) {
	m := room(5, 5, 1, 1, 3, 3)
	before := room(5, 5, 1, 1, 3, 3)

	m.RemoveFixture(2, 2)
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			assert.Equal(t, before.GetBits(row, col), m.GetBits(row, col))
		}
	}
}
