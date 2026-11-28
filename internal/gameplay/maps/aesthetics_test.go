package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
)

// walledTile returns a map with a single floor tile at (2, 2) with a wall on each side.
func walledTile() *maps.TileMap {
	m := maps.NewTileMap(5, 5, 64)
	m.SetBit(2, 2, maps.FLOOR_BIT)
	m.SetBit(2, 2, maps.INTERIOR_WALL_N_BIT)
	m.SetBit(2, 2, maps.INTERIOR_WALL_S_BIT)
	m.SetBit(2, 2, maps.INTERIOR_WALL_E_BIT)
	m.SetBit(2, 2, maps.INTERIOR_WALL_W_BIT)
	return m
}

func TestWithAestheticBitsLeavesTheMapAlone(t *testing.T) {
	m := walledTile()
	before := make([]int64, 0, 25)
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			before = append(before, m.GetBits(row, col))
		}
	}

	decorated := maps.WithAestheticBits(m)

	after := make([]int64, 0, 25)
	for row := 0; row < 5; row++ {
		for col := 0; col < 5; col++ {
			after = append(after, m.GetBits(row, col))
		}
	}
	assert.Equal(t, before, after)
	assert.Equal(t, m.Width(), decorated.Width())
	assert.Equal(t, m.Height(), decorated.Height())
	assert.Equal(t, m.GetBits(2, 2)&decorated.GetBits(2, 2), m.GetBits(2, 2), "stored bits are kept")
}

func TestWithAestheticBitsFacesWallsOutward(t *testing.T) {
	decorated := maps.WithAestheticBits(walledTile())

	// The tile on the far side of each wall shows the wall's outer face
	assert.True(t, decorated.GetBit(1, 2, maps.EXTERIOR_WALL_S_BIT))
	assert.True(t, decorated.GetBit(3, 2, maps.EXTERIOR_WALL_N_BIT))
	assert.True(t, decorated.GetBit(2, 3, maps.EXTERIOR_WALL_W_BIT))
	assert.True(t, decorated.GetBit(2, 1, maps.EXTERIOR_WALL_E_BIT))

	// The floor tile itself has no outer face
	for _, bit := range []maps.TileBitIndex{
		maps.EXTERIOR_WALL_N_BIT, maps.EXTERIOR_WALL_S_BIT, maps.EXTERIOR_WALL_E_BIT, maps.EXTERIOR_WALL_W_BIT,
	} {
		assert.False(t, decorated.GetBit(2, 2, bit))
	}
}

func TestWithAestheticBitsRoundsOuterCorners(t *testing.T) {
	decorated := maps.WithAestheticBits(walledTile())

	assert.True(t, decorated.GetBit(1, 3, maps.EXTERIOR_CORNER_CONCAVE_SW_BIT))
	assert.True(t, decorated.GetBit(1, 1, maps.EXTERIOR_CORNER_CONCAVE_SE_BIT))
	assert.True(t, decorated.GetBit(3, 3, maps.EXTERIOR_CORNER_CONCAVE_NW_BIT))
	assert.True(t, decorated.GetBit(3, 1, maps.EXTERIOR_CORNER_CONCAVE_NE_BIT))
}

func TestWithAestheticBitsNoOuterFaceBetweenFloorTiles(t *testing.T) {
	m := maps.NewTileMap(5, 5, 64)
	m.SetBit(2, 1, maps.FLOOR_BIT)
	m.SetBit(2, 2, maps.FLOOR_BIT)
	m.SetBit(2, 1, maps.INTERIOR_WALL_E_BIT)
	m.SetBit(2, 2, maps.INTERIOR_WALL_W_BIT)

	decorated := maps.WithAestheticBits(m)

	assert.False(t, decorated.GetBit(2, 2, maps.EXTERIOR_WALL_W_BIT))
	assert.False(t, decorated.GetBit(2, 1, maps.EXTERIOR_WALL_E_BIT))
}

func TestWithAestheticBitsCapsTheEndsOfAWall(t *testing.T) {
	m := maps.NewTileMap(6, 6, 64)
	for col := 1; col <= 3; col++ {
		m.SetBit(2, col, maps.FLOOR_BIT)
		m.SetBit(3, col, maps.FLOOR_BIT)
	}
	// A wall between the two rows that stops short of the last column
	for col := 1; col <= 2; col++ {
		m.SetBit(2, col, maps.INTERIOR_WALL_S_BIT)
		m.SetBit(3, col, maps.INTERIOR_WALL_N_BIT)
	}

	decorated := maps.WithAestheticBits(m)

	// The four tiles around the wall's open end each carry a quarter of the cap
	assert.True(t, decorated.GetBit(3, 2, maps.TERMINUS_NE_BIT))
	assert.True(t, decorated.GetBit(3, 3, maps.TERMINUS_NW_BIT))
	assert.True(t, decorated.GetBit(2, 2, maps.TERMINUS_SE_BIT))
	assert.True(t, decorated.GetBit(2, 3, maps.TERMINUS_SW_BIT))

	// The middle of the wall has none
	assert.False(t, decorated.GetBit(3, 1, maps.TERMINUS_NE_BIT))
}
