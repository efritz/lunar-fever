package world

import (
	"slices"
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

// column returns the tiles of a column from one row to another, either way, both included.
func column(col, from, to int) []maps.Tile {
	return line(from, to, func(i int) maps.Tile { return maps.Tile{Row: i, Col: col} })
}

// row returns the tiles of a row from one column to another, either way, both included.
func row(r, from, to int, skip ...int) []maps.Tile {
	var tiles []maps.Tile
	for _, tile := range line(from, to, func(i int) maps.Tile { return maps.Tile{Row: r, Col: i} }) {
		if !slices.Contains(skip, tile.Col) {
			tiles = append(tiles, tile)
		}
	}

	return tiles
}

func line(from, to int, at func(int) maps.Tile) []maps.Tile {
	step := 1
	if to < from {
		step = -1
	}

	var tiles []maps.Tile
	for i := from; ; i += step {
		tiles = append(tiles, at(i))
		if i == to {
			return tiles
		}
	}
}

// snake joins lanes into one sweep.
func snake(lanes ...[]maps.Tile) []maps.Tile {
	return slices.Concat(lanes...)
}

// The sweep of room B of the test map (rows 1 to 5, columns 6 to 10), which is as wide as it is
// tall, from near its bottom left is a snake down and up its columns: it begins at the bottom left
// corner and goes up the first column, over to the next and down it, and so on, a stop on every
// tile.
func TestTheSweepOfARoomIsASnakeFromTheNearestCorner(t *testing.T) {
	ctx := newTestScene().ctx

	sweep, ok := Sweep(ctx, ctx.Rooms.At(3, 8), maps.TileCenter(5, 7))
	require.True(t, ok)

	assert.Equal(t, snake(
		column(6, 5, 1), column(7, 1, 5), column(8, 5, 1), column(9, 1, 5), column(10, 5, 1),
	), tilesOf(sweep))

	// And from near its top right, from that corner
	sweep, ok = Sweep(ctx, ctx.Rooms.At(3, 8), maps.TileCenter(1, 10))
	require.True(t, ok)
	assert.Equal(t, snake(column(10, 1, 5), column(9, 5, 1)), tilesOf(sweep)[:10])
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

	assert.Equal(t, snake(
		column(2, 6, 8), column(3, 12, 8), column(4, 9, 12), column(5, 12, 9), column(6, 9, 12),
		column(7, 12, 9), column(8, 6, 12), column(9, 12, 9), column(10, 9, 12),
	), tilesOf(sweep))
}

// A room taller than it is wide is swept along its rows. A tile under a fixture is left out, and the
// snake goes on with the next tile of the row past it; a wall across a row leaves out nothing, and
// the walk takes the robot round it.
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

	assert.Equal(t, snake(
		row(6, 1, 4), row(5, 4, 1, 2), // the crate at (5, 2)
		row(4, 1, 4), row(3, 4, 1), // the wall east of (3, 2)
		row(2, 1, 4), row(1, 4, 1),
	), tilesOf(sweep))
}
