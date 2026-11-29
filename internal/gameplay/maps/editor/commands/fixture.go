package commands

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// fixtureExtents is the furthest up or to the left of a tile that a fixture covering the
// tile can be anchored.
const fixtureExtents = 8

// AddFixture places a fixture with its top left corner on a tile. It applies where every
// tile the fixture would cover has floor and none of them is covered by another fixture.
func AddFixture(fixture maps.Fixture) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []TileIndex {
			covered := pointsForFixture(row, col, fixture)

			for _, tileIndex := range covered {
				// TODO - ooh also no floor bits in between
				if !m.GetBit(tileIndex.Row, tileIndex.Col, maps.FLOOR_BIT) {
					return nil
				}
			}

			// Look for fixtures anchored up and to the left far enough to reach the new fixture,
			// and anchored anywhere within the new fixture's own tiles.
			for rowOffset := -fixtureExtents; rowOffset < fixture.TileHeight; rowOffset++ {
				for colOffset := -fixtureExtents; colOffset < fixture.TileWidth; colOffset++ {
					if row+rowOffset < 0 || row+rowOffset >= m.Height() || col+colOffset < 0 || col+colOffset >= m.Width() {
						continue
					}

					if other, ok := m.GetFixture(row+rowOffset, col+colOffset); ok {
						for _, tileIndex := range pointsForFixture(row+rowOffset, col+colOffset, other) {
							if slices.Contains(covered, tileIndex) {
								return nil
							}
						}
					}
				}
			}

			return covered
		},
		command: func(m *maps.TileMap, row, col int) Command {
			touched := func() []TileIndex { return fixtureTiles(m, row, col, fixture) }
			return newSnapshotCommand(m, touched, func() { m.PlaceFixture(row, col, fixture) })
		},
	}
}

// RemoveFixture takes away the fixture whose top left corner is on a tile.
func RemoveFixture() Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []TileIndex {
			if fixture, ok := m.GetFixture(row, col); ok {
				return pointsForFixture(row, col, fixture)
			}

			return nil
		},
		command: func(m *maps.TileMap, row, col int) Command {
			// The fixture to remove is whichever is there when the command is executed
			touched := func() []TileIndex {
				fixture, _ := m.GetFixture(row, col)
				return fixtureTiles(m, row, col, fixture)
			}

			return newSnapshotCommand(m, touched, func() { m.RemoveFixture(row, col) })
		},
	}
}

// fixtureTiles returns the tiles that placing or removing the given fixture at (row, col)
// can change: the fixture's own tiles and the tiles bordering them.
func fixtureTiles(m *maps.TileMap, row, col int, fixture maps.Fixture) []TileIndex {
	var tiles []TileIndex
	for r := row - 1; r <= row+fixture.TileHeight; r++ {
		for c := col - 1; c <= col+fixture.TileWidth; c++ {
			if r >= 0 && r < m.Height() && c >= 0 && c < m.Width() {
				tiles = append(tiles, TileIndex{r, c})
			}
		}
	}

	return tiles
}

// pointsForFixture returns the tiles a fixture anchored at (row, col) covers, row by row.
func pointsForFixture(row, col int, fixture maps.Fixture) []TileIndex {
	var points []TileIndex
	for rowOffset := 0; rowOffset < fixture.TileHeight; rowOffset++ {
		for colOffset := 0; colOffset < fixture.TileWidth; colOffset++ {
			points = append(points, TileIndex{row + rowOffset, col + colOffset})
		}
	}

	return points
}
