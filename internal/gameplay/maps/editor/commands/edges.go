package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// A wall or door sits on the edge between a tile and the one below it or to its right: a
// horizontal one is on a tile's south edge, and a vertical one on its east edge.
//
// Each of these edits changes an edge from one kind to another, and applies only where the
// edge is of the kind it changes: a wall goes on an open edge, a door replaces a wall, and
// removing a door leaves the wall it replaced.

// AddWall puts a wall on an open edge.
func AddWall(edge maps.TileEdge) Edit { return changeEdge(edge, maps.EdgeOpen, maps.EdgeWall) }

// RemoveWall opens an edge that has a wall on it.
func RemoveWall(edge maps.TileEdge) Edit { return changeEdge(edge, maps.EdgeWall, maps.EdgeOpen) }

// AddDoor replaces the wall on an edge with a door.
func AddDoor(edge maps.TileEdge) Edit { return changeEdge(edge, maps.EdgeWall, maps.EdgeDoor) }

// RemoveDoor puts back the wall that a door replaced.
func RemoveDoor(edge maps.TileEdge) Edit { return changeEdge(edge, maps.EdgeDoor, maps.EdgeWall) }

// changeEdge returns the edit that changes an edge of a tile from one kind to another. It
// touches the tile and the one on the other side of the edge.
func changeEdge(edge maps.TileEdge, from, to maps.EdgeKind) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []TileIndex {
			return only(m.EdgeIs(row, col, edge, from), row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			nRow, nCol := edge.Neighbor(row, col)

			return newSnapshotCommand(m, tiles(TileIndex{row, col}, TileIndex{nRow, nCol}), func() {
				m.SetEdge(row, col, edge, to)
			})
		},
	}
}
