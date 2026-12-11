package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

// room returns a map with floor on every tile from (row1, col1) to (row2, col2).
func room(width, height, row1, col1, row2, col2 int) *maps.TileMap {
	m := maps.NewTileMap(width, height)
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
	assert.True(t, m.GetAllBits(2, 2, maps.FloorBit, maps.InteriorWallNBit, maps.InteriorWallSBit, maps.InteriorWallWBit))
	assert.True(t, m.GetAllBits(2, 3, maps.FloorBit, maps.InteriorWallNBit, maps.InteriorWallSBit, maps.InteriorWallEBit))
	assert.False(t, m.GetBit(2, 2, maps.InteriorWallEBit))
	assert.False(t, m.GetBit(2, 3, maps.InteriorWallWBit))

	// Nothing is written to the tiles around them
	assert.Zero(t, m.GetBits(1, 2))
	assert.Zero(t, m.GetBits(2, 1))
}

func TestAddFloorAtTheEdgeOfTheMap(t *testing.T) {
	m := maps.NewTileMap(2, 2)
	m.AddFloor(0, 0)

	assert.True(t, m.GetAllBits(0, 0, maps.FloorBit, maps.InteriorWallNBit, maps.InteriorWallSBit, maps.InteriorWallEBit, maps.InteriorWallWBit))
	assert.Zero(t, m.GetBits(0, 1))
	assert.Zero(t, m.GetBits(1, 0))
}

func TestRemoveFloorIsTheReverseOfAddFloor(t *testing.T) {
	m := room(5, 5, 1, 1, 3, 3)
	before := room(5, 5, 1, 1, 3, 3)

	m.RemoveFloor(2, 2)
	assert.Zero(t, m.GetBits(2, 2))
	assert.True(t, m.GetBit(1, 2, maps.InteriorWallSBit))
	assert.True(t, m.GetBit(3, 2, maps.InteriorWallNBit))
	assert.True(t, m.GetBit(2, 1, maps.InteriorWallEBit))
	assert.True(t, m.GetBit(2, 3, maps.InteriorWallWBit))

	m.AddFloor(2, 2)
	for row := range 5 {
		for col := range 5 {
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
	assert.False(t, m.GetBit(3, 2, maps.DoorNBit))
	assert.False(t, m.GetBit(2, 1, maps.DoorEBit))
	assert.True(t, m.GetBit(3, 2, maps.InteriorWallNBit))
	assert.True(t, m.GetBit(2, 1, maps.InteriorWallEBit))
}

func TestSetEdge(t *testing.T) {
	for _, tc := range []struct {
		name             string
		edge             maps.TileEdge
		nRow, nCol       int
		wall, facingWall maps.TileBitIndex
		door, facingDoor maps.TileBitIndex
	}{
		{"south", maps.SouthEdge, 3, 2, maps.InteriorWallSBit, maps.InteriorWallNBit, maps.DoorSBit, maps.DoorNBit},
		{"east", maps.EastEdge, 2, 3, maps.InteriorWallEBit, maps.InteriorWallWBit, maps.DoorEBit, maps.DoorWBit},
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
	m.SetBit(2, 2, maps.InteriorWallSBit)

	assert.False(t, m.EdgeIs(2, 2, maps.SouthEdge, maps.EdgeOpen))
	assert.False(t, m.EdgeIs(2, 2, maps.SouthEdge, maps.EdgeWall))
}

func TestPlaceAndRemoveFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FixtureBench]
	m := room(8, 8, 1, 1, 6, 6)
	before := room(8, 8, 1, 1, 6, 6)

	m.PlaceFixture(3, 3, bench)

	fixture, ok := m.GetFixture(3, 3)
	assert.True(t, ok)
	assert.Equal(t, bench, fixture)

	// The fixture is walled off from the floor around it, on both sides of each edge
	assert.True(t, m.GetBit(3, 3, maps.FixtureWallNBit))
	assert.True(t, m.GetBit(2, 3, maps.FixtureWallSBit))
	assert.True(t, m.GetBit(3, 3, maps.FixtureWallWBit))
	assert.True(t, m.GetBit(3, 2, maps.FixtureWallEBit))

	lastRow, lastCol := 3+bench.TileHeight-1, 3+bench.TileWidth-1
	assert.True(t, m.GetBit(lastRow, lastCol, maps.FixtureWallSBit))
	assert.True(t, m.GetBit(lastRow+1, lastCol, maps.FixtureWallNBit))
	assert.True(t, m.GetBit(lastRow, lastCol, maps.FixtureWallEBit))
	assert.True(t, m.GetBit(lastRow, lastCol+1, maps.FixtureWallWBit))

	m.RemoveFixture(3, 3)
	_, ok = m.GetFixture(3, 3)
	assert.False(t, ok)
	for row := range 8 {
		for col := range 8 {
			assert.Equal(t, before.GetBits(row, col), m.GetBits(row, col), "tile (%d, %d)", row, col)
		}
	}
}

func TestPlaceFixtureAgainstTheEdgeOfTheFloor(t *testing.T) {
	bench := maps.Fixtures[maps.FixtureBench]
	m := room(8, 8, 1, 1, 6, 6)

	// Nothing beyond the floor is walled, and nothing is written off the map
	m.PlaceFixture(1, 1, bench)
	assert.False(t, m.GetBit(1, 1, maps.FixtureWallNBit))
	assert.False(t, m.GetBit(1, 1, maps.FixtureWallWBit))
	assert.Zero(t, m.GetBits(0, 1))
	assert.Zero(t, m.GetBits(1, 0))
}

func TestRemoveFixtureWhereThereIsNone(t *testing.T) {
	m := room(5, 5, 1, 1, 3, 3)
	before := room(5, 5, 1, 1, 3, 3)

	m.RemoveFixture(2, 2)
	for row := range 5 {
		for col := range 5 {
			assert.Equal(t, before.GetBits(row, col), m.GetBits(row, col))
		}
	}
}

func TestHasBarrier(t *testing.T) {
	m := room(6, 5, 1, 1, 3, 4)
	north, south, east := maps.TileSides[0], maps.TileSides[1], maps.TileSides[3]

	assert.False(t, m.HasBarrier(2, 2, east))
	assert.True(t, m.HasBarrier(1, 2, north), "the wall around the floor")

	m.SetEdge(2, 2, maps.EastEdge, maps.EdgeWall)
	assert.True(t, m.HasBarrier(2, 2, east))
	assert.True(t, m.HasBarrier(2, 3, maps.TileSides[2]), "from the far side")

	m.SetEdge(2, 2, maps.SouthEdge, maps.EdgeDoor)
	assert.True(t, m.HasBarrier(2, 2, south))

	// A fixture stops a body and not the air.
	m.SetEdge(2, 2, maps.EastEdge, maps.EdgeOpen)
	m.PlaceFixture(2, 3, maps.Fixtures[maps.FixtureBench])
	assert.False(t, m.CanStep(2, 2, east))
	assert.False(t, m.HasBarrier(2, 2, east))
}

func TestHasWall(t *testing.T) {
	m := room(6, 5, 1, 1, 3, 4)
	north, south, west, east := maps.TileSides[0], maps.TileSides[1], maps.TileSides[2], maps.TileSides[3]

	assert.True(t, m.HasWall(1, 2, north), "the wall around the floor")
	assert.False(t, m.HasWall(2, 2, east))

	m.SetEdge(2, 2, maps.EastEdge, maps.EdgeWall)
	assert.True(t, m.HasWall(2, 2, east))
	assert.True(t, m.HasWall(2, 3, west), "from the far side")

	m.SetEdge(2, 2, maps.SouthEdge, maps.EdgeDoor)
	assert.False(t, m.HasWall(2, 2, south), "a door is not a wall")

	m.SetEdge(2, 2, maps.EastEdge, maps.EdgeOpen)
	m.PlaceFixture(2, 3, maps.Fixtures[maps.FixtureBench])
	assert.False(t, m.HasWall(2, 2, east), "nor is a fixture")
}

func TestOppositeSide(t *testing.T) {
	for _, side := range maps.TileSides {
		row, col := side.Neighbor(3, 3)
		backRow, backCol := side.Opposite().Neighbor(row, col)

		assert.Equal(t, [2]int{3, 3}, [2]int{backRow, backCol})
	}

	assert.Equal(t, maps.TileSides[0], maps.SouthEdge.Side().Opposite())
	assert.Equal(t, maps.TileSides[2], maps.EastEdge.Side().Opposite())
}
