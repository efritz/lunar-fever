package edits

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/game/maps"
)

// AddFixture places a fixture with its top left corner on a tile. It applies where every
// tile the fixture would cover has floor, none of them is covered by another fixture or
// has one of the items on it, and no wall or door stands between two of them: a fixture
// is one thing, and does not lie through a wall.
func AddFixture(fixture maps.Fixture, items *maps.Items) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			covered := pointsForFixture(row, col, fixture)

			for _, tile := range covered {
				if !m.GetBit(tile.Row, tile.Col, maps.FloorBit) {
					return nil
				}
				if _, ok := m.FixtureCovering(tile.Row, tile.Col); ok {
					return nil
				}
				if _, ok := items.At(tile.Row, tile.Col); ok {
					return nil
				}

				// Each edge between two covered tiles is the south or the east edge of one of them.
				for _, edge := range []maps.TileEdge{maps.SouthEdge, maps.EastEdge} {
					nRow, nCol := edge.Neighbor(tile.Row, tile.Col)
					if slices.Contains(covered, maps.Tile{nRow, nCol}) && m.HasBarrier(tile.Row, tile.Col, edge.Side()) {
						return nil
					}
				}
			}

			return covered
		},
		command: func(m *maps.TileMap, row, col int) Command {
			touched := func() []maps.Tile { return fixtureTiles(m, row, col, fixture) }
			return newSnapshotCommand(m, touched, func() { m.PlaceFixture(row, col, fixture) })
		},
	}
}

// RemoveFixture takes away the fixture of the given kind whose top left corner is on a tile,
// and leaves a fixture of another kind where it is.
func RemoveFixture(of maps.Fixture) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			if fixture, ok := m.GetFixture(row, col); ok && fixture.Bit == of.Bit {
				return pointsForFixture(row, col, fixture)
			}

			return nil
		},
		command: func(m *maps.TileMap, row, col int) Command {
			// The fixture to remove is whichever is there when the command is executed
			touched := func() []maps.Tile {
				fixture, _ := m.GetFixture(row, col)
				return fixtureTiles(m, row, col, fixture)
			}

			return newSnapshotCommand(m, touched, func() { m.RemoveFixture(row, col) })
		},
	}
}

// fixtureTiles returns the tiles that placing or removing the given fixture at (row, col)
// can change: the fixture's own tiles and the tiles bordering them.
func fixtureTiles(m *maps.TileMap, row, col int, fixture maps.Fixture) []maps.Tile {
	var tiles []maps.Tile
	for r := row - 1; r <= row+fixture.TileHeight; r++ {
		for c := col - 1; c <= col+fixture.TileWidth; c++ {
			if r >= 0 && r < m.Height() && c >= 0 && c < m.Width() {
				tiles = append(tiles, maps.Tile{r, c})
			}
		}
	}

	return tiles
}

// pointsForFixture returns the tiles a fixture anchored at (row, col) covers, row by row.
func pointsForFixture(row, col int, fixture maps.Fixture) []maps.Tile {
	var points []maps.Tile
	for rowOffset := 0; rowOffset < fixture.TileHeight; rowOffset++ {
		for colOffset := 0; colOffset < fixture.TileWidth; colOffset++ {
			points = append(points, maps.Tile{row + rowOffset, col + colOffset})
		}
	}

	return points
}
