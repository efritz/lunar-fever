package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// Adding or removing floor changes the walls between the tile and the four around it.
func floorTiles(row, col int) func() []TileIndex {
	touched := []TileIndex{{row, col}}
	for _, side := range maps.TileSides {
		nRow, nCol := side.Neighbor(row, col)
		touched = append(touched, TileIndex{nRow, nCol})
	}

	return tiles(touched...)
}

// AddFloor puts floor on a tile that has none.
func AddFloor() Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []TileIndex {
			return only(!m.GetBit(row, col, maps.FLOOR_BIT), row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return newSnapshotCommand(m, floorTiles(row, col), func() { m.AddFloor(row, col) })
		},
	}
}

// RemoveFloor takes the floor from a tile that has it.
func RemoveFloor() Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []TileIndex {
			return only(m.GetBit(row, col, maps.FLOOR_BIT), row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return newSnapshotCommand(m, floorTiles(row, col), func() { m.RemoveFloor(row, col) })
		},
	}
}
