package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

// walledTile returns a map with a single floor tile at (2, 2) with a wall on each side.
func walledTile() *maps.TileMap {
	m := maps.NewTileMap(5, 5)
	m.SetBit(2, 2, maps.FloorBit)
	m.SetBit(2, 2, maps.InteriorWallNBit)
	m.SetBit(2, 2, maps.InteriorWallSBit)
	m.SetBit(2, 2, maps.InteriorWallEBit)
	m.SetBit(2, 2, maps.InteriorWallWBit)
	return m
}

func TestWithAestheticBitsLeavesTheMapAlone(t *testing.T) {
	m := walledTile()
	before := make([]int64, 0, 25)
	for row := range 5 {
		for col := range 5 {
			before = append(before, m.GetBits(row, col))
		}
	}

	decorated := maps.WithAestheticBits(m)

	after := make([]int64, 0, 25)
	for row := range 5 {
		for col := range 5 {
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
	assert.True(t, decorated.GetBit(1, 2, maps.ExteriorWallSBit))
	assert.True(t, decorated.GetBit(3, 2, maps.ExteriorWallNBit))
	assert.True(t, decorated.GetBit(2, 3, maps.ExteriorWallWBit))
	assert.True(t, decorated.GetBit(2, 1, maps.ExteriorWallEBit))

	// The floor tile itself has no outer face
	for _, bit := range []maps.TileBitIndex{
		maps.ExteriorWallNBit, maps.ExteriorWallSBit, maps.ExteriorWallEBit, maps.ExteriorWallWBit,
	} {
		assert.False(t, decorated.GetBit(2, 2, bit))
	}
}

func TestWithAestheticBitsRoundsOuterCorners(t *testing.T) {
	decorated := maps.WithAestheticBits(walledTile())

	assert.True(t, decorated.GetBit(1, 3, maps.ExteriorCornerConcaveSWBit))
	assert.True(t, decorated.GetBit(1, 1, maps.ExteriorCornerConcaveSEBit))
	assert.True(t, decorated.GetBit(3, 3, maps.ExteriorCornerConcaveNWBit))
	assert.True(t, decorated.GetBit(3, 1, maps.ExteriorCornerConcaveNEBit))
}

func TestWithAestheticBitsNoOuterFaceBetweenFloorTiles(t *testing.T) {
	m := maps.NewTileMap(5, 5)
	m.SetBit(2, 1, maps.FloorBit)
	m.SetBit(2, 2, maps.FloorBit)
	m.SetBit(2, 1, maps.InteriorWallEBit)
	m.SetBit(2, 2, maps.InteriorWallWBit)

	decorated := maps.WithAestheticBits(m)

	assert.False(t, decorated.GetBit(2, 2, maps.ExteriorWallWBit))
	assert.False(t, decorated.GetBit(2, 1, maps.ExteriorWallEBit))
}

func TestWithAestheticBitsCapsTheEndsOfAWall(t *testing.T) {
	m := maps.NewTileMap(6, 6)
	for col := 1; col <= 3; col++ {
		m.SetBit(2, col, maps.FloorBit)
		m.SetBit(3, col, maps.FloorBit)
	}
	// A wall between the two rows that stops short of the last column
	for col := 1; col <= 2; col++ {
		m.SetBit(2, col, maps.InteriorWallSBit)
		m.SetBit(3, col, maps.InteriorWallNBit)
	}

	decorated := maps.WithAestheticBits(m)

	// The four tiles around the wall's open end each carry a quarter of the cap
	assert.True(t, decorated.GetBit(3, 2, maps.TerminusNEBit))
	assert.True(t, decorated.GetBit(3, 3, maps.TerminusNWBit))
	assert.True(t, decorated.GetBit(2, 2, maps.TerminusSEBit))
	assert.True(t, decorated.GetBit(2, 3, maps.TerminusSWBit))

	// The middle of the wall has none
	assert.False(t, decorated.GetBit(3, 1, maps.TerminusNEBit))
}
