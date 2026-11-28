package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// Adding or removing floor changes the walls between the tile and the four around it.
func floorTiles(row, col int) func() []TileIndex {
	return tiles(TileIndex{row, col}, TileIndex{row - 1, col}, TileIndex{row + 1, col}, TileIndex{row, col - 1}, TileIndex{row, col + 1})
}

func NewAddFloorMapCommandFactory() MapCommandFactory {
	return NewMapCommandFactory(NewAddFloorMapCommand, func(m *maps.TileMap, row, col int) []TileIndex {
		return only(!m.GetBit(row, col, maps.FLOOR_BIT), row, col)
	})
}

func NewAddFloorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newSnapshotCommand(m, floorTiles(row, col), func() { m.AddFloor(row, col) })
}

func NewRemoveFloorMapCommandFactory() MapCommandFactory {
	return NewMapCommandFactory(NewRemoveFloorMapCommand, func(m *maps.TileMap, row, col int) []TileIndex {
		return only(m.GetBit(row, col, maps.FLOOR_BIT), row, col)
	})
}

func NewRemoveFloorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newSnapshotCommand(m, floorTiles(row, col), func() { m.RemoveFloor(row, col) })
}
