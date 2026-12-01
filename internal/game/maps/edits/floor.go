package edits

import "github.com/efritz/lunar-fever/internal/game/maps"

// Adding or removing floor changes the walls between the tile and the four around it.
func floorTiles(row, col int) func() []maps.Tile {
	touched := []maps.Tile{{row, col}}
	for _, side := range maps.TileSides {
		nRow, nCol := side.Neighbor(row, col)
		touched = append(touched, maps.Tile{nRow, nCol})
	}

	return tiles(touched...)
}

// AddFloor puts floor on a tile that has none.
func AddFloor() Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			return only(!m.GetBit(row, col, maps.FloorBit), row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return newSnapshotCommand(m, floorTiles(row, col), func() { m.AddFloor(row, col) })
		},
	}
}

// RemoveFloor takes the floor from a tile that has it and nothing on it: not from under
// a fixture, and not from under one of the items, which would be left over nothing.
func RemoveFloor(items *maps.Items) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			_, taken := items.At(row, col)
			return only(m.CanHoldItem(row, col) && !taken, row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return newSnapshotCommand(m, floorTiles(row, col), func() { m.RemoveFloor(row, col) })
		},
	}
}
