package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// A wall or door sits on the edge between a tile and the one below it or to its right. A
// horizontal one is on a tile's south edge, and a vertical one on its east edge.
//
// Each command changes an edge from one kind to another, and applies only where the edge is
// of the kind it changes: a wall goes on an open edge, a door replaces a wall, and removing
// a door leaves the wall it replaced.

// newEdgeCommand returns a command that makes an edge of a tile the given kind.
func newEdgeCommand(m *maps.TileMap, row, col int, edge maps.TileEdge, to maps.EdgeKind) MapCommand {
	nRow, nCol := edge.Neighbor(row, col)

	return newSnapshotCommand(m, tiles(TileIndex{row, col}, TileIndex{nRow, nCol}), func() {
		m.SetEdge(row, col, edge, to)
	})
}

// newEdgeCommandFactory returns a factory for commands that change an edge from one kind to
// another.
func newEdgeCommandFactory(edge maps.TileEdge, from, to maps.EdgeKind) MapCommandFactory {
	create := func(m *maps.TileMap, row, col int) MapCommand {
		return newEdgeCommand(m, row, col, edge, to)
	}

	return NewMapCommandFactory(create, func(m *maps.TileMap, row, col int) []TileIndex {
		return only(m.EdgeIs(row, col, edge, from), row, col)
	})
}

func NewAddHorizontalWallMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.SouthEdge, maps.EdgeOpen, maps.EdgeWall)
}

func NewAddVerticalWallMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.EastEdge, maps.EdgeOpen, maps.EdgeWall)
}

func NewRemoveHorizontalWallMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.SouthEdge, maps.EdgeWall, maps.EdgeOpen)
}

func NewRemoveVerticalWallMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.EastEdge, maps.EdgeWall, maps.EdgeOpen)
}

func NewAddHorizontalDoorMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.SouthEdge, maps.EdgeWall, maps.EdgeDoor)
}

func NewAddVerticalDoorMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.EastEdge, maps.EdgeWall, maps.EdgeDoor)
}

func NewRemoveHorizontalDoorMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.SouthEdge, maps.EdgeDoor, maps.EdgeWall)
}

func NewRemoveVerticalDoorMapCommandFactory() MapCommandFactory {
	return newEdgeCommandFactory(maps.EastEdge, maps.EdgeDoor, maps.EdgeWall)
}

func NewAddHorizontalWallMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.SouthEdge, maps.EdgeWall)
}

func NewAddVerticalWallMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.EastEdge, maps.EdgeWall)
}

func NewRemoveHorizontalWallMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.SouthEdge, maps.EdgeOpen)
}

func NewRemoveVerticalWallMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.EastEdge, maps.EdgeOpen)
}

func NewAddHorizontalDoorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.SouthEdge, maps.EdgeDoor)
}

func NewAddVerticalDoorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.EastEdge, maps.EdgeDoor)
}

func NewRemoveHorizontalDoorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.SouthEdge, maps.EdgeWall)
}

func NewRemoveVerticalDoorMapCommand(m *maps.TileMap, row, col int) MapCommand {
	return newEdgeCommand(m, row, col, maps.EastEdge, maps.EdgeWall)
}
