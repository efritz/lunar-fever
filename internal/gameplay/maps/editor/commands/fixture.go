package commands

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// fixtureExtents is the furthest up or to the left of a tile that a fixture covering the
// tile can be anchored.
const fixtureExtents = 8

func NewAddFixtureMapCommandFactory(fixture maps.Fixture) MapCommandFactory {
	create := func(m *maps.TileMap, row, col int) MapCommand {
		return NewAddFixtureMapCommand(m, row, col, fixture)
	}

	return NewMapCommandFactory(create, func(m *maps.TileMap, row, col int) []TileIndex {
		tiles := pointsForFixture(row, col, fixture)

		for _, tileIndex := range tiles {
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

				if fixture, ok := m.GetFixture(row+rowOffset, col+colOffset); ok {
					for _, tileIndex := range pointsForFixture(row+rowOffset, col+colOffset, fixture) {
						if slices.Contains(tiles, tileIndex) {
							return nil
						}
					}
				}
			}
		}

		return tiles
	})
}

func NewAddFixtureMapCommand(m *maps.TileMap, row, col int, fixture maps.Fixture) MapCommand {
	touched := func() []TileIndex { return fixtureTiles(m, row, col, fixture) }
	return newSnapshotCommand(m, touched, func() { m.PlaceFixture(row, col, fixture) })
}

func NewRemoveFixtureMapCommandFactory(fixture maps.Fixture) MapCommandFactory {
	return NewMapCommandFactory(NewRemoveFixtureMapCommand, func(m *maps.TileMap, row, col int) []TileIndex {
		if fixture, ok := m.GetFixture(row, col); ok {
			return pointsForFixture(row, col, fixture)
		}

		return nil
	})
}

func NewRemoveFixtureMapCommand(m *maps.TileMap, row, col int) MapCommand {
	// The fixture to remove is whichever is there when the command is executed
	touched := func() []TileIndex {
		fixture, _ := m.GetFixture(row, col)
		return fixtureTiles(m, row, col, fixture)
	}

	return newSnapshotCommand(m, touched, func() { m.RemoveFixture(row, col) })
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
