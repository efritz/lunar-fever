package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tilesOf returns the tiles of the stops of a routine, in order.
func tilesOf(routine Routine) []maps.Tile {
	var tiles []maps.Tile
	for _, step := range routine.Steps {
		tiles = append(tiles, step.Stop.Tile)
	}

	return tiles
}

// The sweep of room B of the test map (rows 1 to 5, columns 6 to 10) from near its bottom left
// begins on the bottom row at the left, and goes back and forth up the rows, a stop at each end.
func TestTheSweepOfARoomGoesBackAndForthFromTheNearestCorner(t *testing.T) {
	ctx := newTestScene().ctx

	sweep, ok := Sweep(ctx, ctx.Rooms.At(3, 8), maps.TileCenter(5, 7))
	require.True(t, ok)

	assert.Equal(t, []maps.Tile{
		{Row: 5, Col: 6}, {Row: 5, Col: 10},
		{Row: 4, Col: 10}, {Row: 4, Col: 6},
		{Row: 3, Col: 6}, {Row: 3, Col: 10},
		{Row: 2, Col: 10}, {Row: 2, Col: 6},
		{Row: 1, Col: 6}, {Row: 1, Col: 10},
	}, tilesOf(sweep))
}

// Room C of the test map takes in the two corridors that open into it with no door. A wall across
// two rows (the stub east of (9, 6) and (10, 6)) breaks each into two runs. The sweep from near the
// top left of the hall begins at its bottom left corner, nearer than the top of the corridors, goes
// back and forth up the hall, finishes the part west of the stub and the corridor to room A above it,
// and then the part east of the stub and the corridor to room B.
func TestTheSweepOfARoomBreaksARowAtAWallAndFinishesOnePartBeforeTheNext(t *testing.T) {
	ctx := newTestScene().ctx

	sweep, ok := Sweep(ctx, ctx.Rooms.At(11, 5), maps.TileCenter(9, 3))
	require.True(t, ok)

	assert.Equal(t, []maps.Tile{
		{Row: 12, Col: 3}, {Row: 12, Col: 10},
		{Row: 11, Col: 10}, {Row: 11, Col: 3},
		{Row: 10, Col: 3}, {Row: 10, Col: 6}, {Row: 9, Col: 6}, {Row: 9, Col: 3},
		{Row: 8, Col: 3}, {Row: 8, Col: 2}, {Row: 7, Col: 2}, {Row: 6, Col: 2},
		{Row: 9, Col: 7}, {Row: 9, Col: 10}, {Row: 10, Col: 10}, {Row: 10, Col: 7},
		{Row: 8, Col: 8}, {Row: 7, Col: 8}, {Row: 6, Col: 8},
	}, tilesOf(sweep))
}
