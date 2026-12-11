package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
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

// The sweep of room B of the test map (rows 1 to 5, columns 6 to 10), which is as wide as it is
// tall, from near its bottom left is a snake down and up its columns: it begins at the bottom left
// corner and goes up the first column, over to the next and down it, and so on, a stop at each end
// of each column.
func TestTheSweepOfARoomIsASnakeFromTheNearestCorner(t *testing.T) {
	ctx := newTestScene().ctx

	sweep, ok := Sweep(ctx, ctx.Rooms.At(3, 8), maps.TileCenter(5, 7))
	require.True(t, ok)

	assert.Equal(t, []maps.Tile{
		{Row: 5, Col: 6}, {Row: 1, Col: 6},
		{Row: 1, Col: 7}, {Row: 5, Col: 7},
		{Row: 5, Col: 8}, {Row: 1, Col: 8},
		{Row: 1, Col: 9}, {Row: 5, Col: 9},
		{Row: 5, Col: 10}, {Row: 1, Col: 10},
	}, tilesOf(sweep))

	// And from near its top right, from that corner
	sweep, ok = Sweep(ctx, ctx.Rooms.At(3, 8), maps.TileCenter(1, 10))
	require.True(t, ok)
	assert.Equal(t, []maps.Tile{{Row: 1, Col: 10}, {Row: 5, Col: 10}, {Row: 5, Col: 9}, {Row: 1, Col: 9}}, tilesOf(sweep)[:4])
}

// Room C of the test map takes in the two corridors that open into it with no door, so its bounds
// are rows 6 to 12 and columns 2 to 10, wider than tall: the snake goes down and up the columns from
// the top left corner, the nearer of two as near. A column that has tiles of the room apart (column
// 3, whose corridor tile at row 8 joins the hall below it, and column 2, the corridor alone) is gone
// along where the room is, and the wall stub across two rows breaks no column.
func TestTheSweepOfARoomGoesAlongEachColumnWhereTheRoomIs(t *testing.T) {
	ctx := newTestScene().ctx

	sweep, ok := Sweep(ctx, ctx.Rooms.At(11, 5), maps.TileCenter(9, 3))
	require.True(t, ok)

	assert.Equal(t, []maps.Tile{
		{Row: 6, Col: 2}, {Row: 8, Col: 2},
		{Row: 12, Col: 3}, {Row: 8, Col: 3},
		{Row: 9, Col: 4}, {Row: 12, Col: 4},
		{Row: 12, Col: 5}, {Row: 9, Col: 5},
		{Row: 9, Col: 6}, {Row: 12, Col: 6},
		{Row: 12, Col: 7}, {Row: 9, Col: 7},
		{Row: 6, Col: 8}, {Row: 12, Col: 8},
		{Row: 12, Col: 9}, {Row: 9, Col: 9},
		{Row: 9, Col: 10}, {Row: 12, Col: 10},
	}, tilesOf(sweep))
}

// A room taller than it is wide is swept along its rows. A fixture in a row ends a stretch, and the
// snake goes on with the next tile of the row past it; a wall across a row does the same.
func TestTheSweepOfATallRoomGoesAlongItsRowsAndRoundWhatIsInTheWay(t *testing.T) {
	tileMap := maps.NewTileMap(6, 9)
	for row := 1; row <= 6; row++ {
		for col := 1; col <= 4; col++ {
			tileMap.AddFloor(row, col)
		}
	}
	tileMap.PlaceFixture(5, 2, maps.Fixtures[maps.FixtureCrate])
	tileMap.SetEdge(3, 2, maps.EastEdge, maps.EdgeWall)
	ctx := New(tileMap, navmesh.Construct(tileMap))

	sweep, ok := Sweep(ctx, ctx.Rooms.At(1, 1), maps.TileCenter(6, 1))
	require.True(t, ok)

	assert.Equal(t, []maps.Tile{
		{Row: 6, Col: 1}, {Row: 6, Col: 4},
		{Row: 5, Col: 4}, {Row: 5, Col: 3}, {Row: 5, Col: 1}, // the crate at (5, 2)
		{Row: 4, Col: 1}, {Row: 4, Col: 4},
		{Row: 3, Col: 4}, {Row: 3, Col: 3}, {Row: 3, Col: 2}, {Row: 3, Col: 1}, // the wall east of (3, 2)
		{Row: 2, Col: 1}, {Row: 2, Col: 4},
		{Row: 1, Col: 4}, {Row: 1, Col: 1},
	}, tilesOf(sweep))
}
