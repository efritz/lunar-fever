package maps_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

func TestTileAt(t *testing.T) {
	for _, tc := range []struct {
		name     string
		point    math.Vector
		expected maps.Tile
	}{
		{"inside a tile", math.Vector{X: 200, Y: 70}, maps.Tile{Row: 1, Col: 3}},
		{"the top left corner of a tile is in it", math.Vector{X: 128, Y: 64}, maps.Tile{Row: 1, Col: 2}},
		{"the center of a tile", maps.TileCenter(4, 7), maps.Tile{Row: 4, Col: 7}},
		{"just above the map", math.Vector{X: 100, Y: -0.5}, maps.Tile{Row: -1, Col: 1}},
		{"just left of the map", math.Vector{X: -0.5, Y: 100}, maps.Tile{Row: 1, Col: -1}},
		{"a tile and a half above and to the left", math.Vector{X: -96, Y: -96}, maps.Tile{Row: -2, Col: -2}},
	} {
		assert.Equal(t, tc.expected, maps.TileAt(tc.point), tc.name)
	}
}

func TestTileOriginAndCenter(t *testing.T) {
	assert.Equal(t, math.Vector{X: 192, Y: 128}, maps.TileOrigin(2, 3))
	assert.Equal(t, math.Vector{X: 224, Y: 160}, maps.TileCenter(2, 3))
	assert.Equal(t, math.Vector{X: -64, Y: -64}, maps.TileOrigin(-1, -1))
}

func TestTilesIn(t *testing.T) {
	area := func(x1, y1, x2, y2 float32) math.Rect {
		return math.Rect{Min: math.Vector{X: x1, Y: y1}, Max: math.Vector{X: x2, Y: y2}}
	}

	// A tile that the area reaches any part of is in the range.
	assert.Equal(t, maps.TileRange{StartRow: 1, EndRow: 4, StartCol: 0, EndCol: 3}, maps.TilesIn(area(10, 64, 130, 200), 20, 20))

	// The range stops at the sides of the map.
	assert.Equal(t, maps.TileRange{StartRow: 0, EndRow: 5, StartCol: 0, EndCol: 4}, maps.TilesIn(area(-500, -500, 5000, 5000), 4, 5))

	// An area off the map has no tiles.
	off := maps.TilesIn(area(-500, -500, -100, -100), 4, 5)
	assert.LessOrEqual(t, off.EndRow, off.StartRow)
	assert.LessOrEqual(t, off.EndCol, off.StartCol)
}

func TestEdgeOnSide(t *testing.T) {
	for _, tc := range []struct {
		name     string
		tile     maps.Tile
		side     maps.TileSide
		expected maps.EdgeRef
	}{
		{"north is the south edge of the tile above", maps.Tile{Row: 4, Col: 7}, maps.NorthSide, maps.EdgeRef{Row: 3, Col: 7, Edge: maps.SouthEdge}},
		{"south is the tile's own", maps.Tile{Row: 4, Col: 7}, maps.SouthSide, maps.EdgeRef{Row: 4, Col: 7, Edge: maps.SouthEdge}},
		{"west is the east edge of the tile to the left", maps.Tile{Row: 4, Col: 7}, maps.WestSide, maps.EdgeRef{Row: 4, Col: 6, Edge: maps.EastEdge}},
		{"east is the tile's own", maps.Tile{Row: 4, Col: 7}, maps.EastSide, maps.EdgeRef{Row: 4, Col: 7, Edge: maps.EastEdge}},
		{"north of the top row is off the map", maps.Tile{Row: 0, Col: 2}, maps.NorthSide, maps.EdgeRef{Row: -1, Col: 2, Edge: maps.SouthEdge}},
		{"west of the left column is off the map", maps.Tile{Row: 2, Col: 0}, maps.WestSide, maps.EdgeRef{Row: 2, Col: -1, Edge: maps.EastEdge}},
	} {
		edge := maps.EdgeOnSide(tc.tile, tc.side)
		assert.Equal(t, tc.expected, edge, tc.name)

		// The edge is the one between the tile and its neighbor on that side
		row, col := tc.side.Neighbor(tc.tile.Row, tc.tile.Col)
		assert.Equal(t, edge, maps.EdgeOnSide(maps.Tile{Row: row, Col: col}, tc.side.Opposite()), tc.name)
	}
}

func TestEdgeRefEnds(t *testing.T) {
	from, to := maps.EdgeRef{Row: 5, Col: 2, Edge: maps.SouthEdge}.Ends()
	assert.Equal(t, math.Vector{X: 2 * 64, Y: 6 * 64}, from)
	assert.Equal(t, math.Vector{X: 3 * 64, Y: 6 * 64}, to)

	from, to = maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}.Ends()
	assert.Equal(t, math.Vector{X: 6 * 64, Y: 3 * 64}, from)
	assert.Equal(t, math.Vector{X: 6 * 64, Y: 4 * 64}, to)

	// The hull above the top row lies along the top of the map
	from, to = maps.EdgeRef{Row: -1, Col: 2, Edge: maps.SouthEdge}.Ends()
	assert.Equal(t, float32(0), from.Y)
	assert.Equal(t, float32(0), to.Y)
}

func TestTileSideDirection(t *testing.T) {
	for _, side := range maps.TileSides {
		row, col := side.Neighbor(3, 3)
		assert.Equal(t, maps.TileCenter(row, col).Sub(maps.TileCenter(3, 3)).Normalize(), side.Direction())
	}
}

func TestTileMapClone(t *testing.T) {
	m := maps.NewTestMap()
	clone := m.Clone()

	assert.Equal(t, m, clone)

	clone.RemoveFloor(1, 1)
	assert.True(t, m.GetBit(1, 1, maps.FloorBit), "a change to the clone leaves the map as it was")
	assert.False(t, clone.GetBit(1, 1, maps.FloorBit))
}
