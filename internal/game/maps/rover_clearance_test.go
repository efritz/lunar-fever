package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func floorBlock(rows, cols int) *maps.TileMap {
	m := maps.NewTileMap(cols+4, rows+4)
	for row := 2; row < 2+rows; row++ {
		for col := 2; col < 2+cols; col++ {
			m.AddFloor(row, col)
		}
	}

	return m
}

// A rover is 3.4 tiles by 3.8, so it needs the tile it is on and a tile and a half round it
// to the side and two ahead and behind, with nothing in them but floor.
func TestARoverNeedsTheRoomOfItsBody(t *testing.T) {
	m := floorBlock(8, 8)

	assert.NoError(t, m.RoverClearance(6, 5, nil), "in the middle of an open floor")
	assert.Error(t, m.RoverClearance(6, 2, nil), "the edge of the floor is within a tile and a half")
	assert.Error(t, m.RoverClearance(2, 5, nil))
	assert.Error(t, m.RoverClearance(0, 0, nil), "there is no floor")

	m.PlaceFixture(7, 7, maps.Fixtures[maps.FixtureCrate])
	assert.Error(t, m.RoverClearance(6, 5, nil), "a crate two tiles off, in the body")
	assert.NoError(t, m.RoverClearance(5, 4, nil), "a crate beside the body, out of it")
}

func TestARoverIsNotParkedAcrossAWallOrADoor(t *testing.T) {
	m := floorBlock(8, 8)
	require.NoError(t, m.RoverClearance(6, 5, nil))

	m.SetEdge(6, 6, maps.EastEdge, maps.EdgeWall)
	err := m.RoverClearance(6, 5, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "wall or a door")

	m.SetEdge(6, 6, maps.EastEdge, maps.EdgeDoor)
	assert.Error(t, m.RoverClearance(6, 5, nil))
}

func TestARoverIsNotParkedInTheRoomOfAnother(t *testing.T) {
	m := floorBlock(10, 14)
	here := maps.Tile{Row: 6, Col: 5}

	assert.Error(t, m.RoverClearance(6, 5, []maps.Tile{{Row: 6, Col: 8}}), "three tiles away is inside 3.4")
	assert.NoError(t, m.RoverClearance(6, 5, []maps.Tile{{Row: 6, Col: 9}}), "four tiles away is clear")
	assert.Error(t, m.RoverClearance(5, 5, []maps.Tile{{Row: 8, Col: 5}}), "along: three tiles is within 3.8")
	assert.NoError(t, m.RoverClearance(6, 5, []maps.Tile{here}), "itself does not count")
}
