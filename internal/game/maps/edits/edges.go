package edits

import "github.com/efritz/lunar-fever/internal/game/maps"

// A wall or door sits on the edge between a tile and the one below it or to its right: a
// horizontal one is on a tile's south edge, and a vertical one on its east edge.
//
// Each of these edits changes an edge from one kind to another, and applies only where the
// edge is of the kind it changes: a wall goes on an open edge, a door replaces a wall, and
// removing a door leaves the wall it replaced.

// AddWall puts a wall on an open edge. It does not apply to an edge between two tiles
// that one fixture covers, as AddFixture does not place a fixture across a wall.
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
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			if from == maps.EdgeOpen && underOneFixture(m, row, col, edge) {
				return nil
			}

			return only(m.EdgeIs(row, col, edge, from), row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			nRow, nCol := edge.Neighbor(row, col)

			return newSnapshotCommand(m, tiles(maps.Tile{row, col}, maps.Tile{nRow, nCol}), func() {
				m.SetEdge(row, col, edge, to)
			})
		},
	}
}

// underOneFixture returns true if the tiles on both sides of an edge are covered by the
// same fixture, which a wall on the edge would cut in two.
func underOneFixture(m *maps.TileMap, row, col int, edge maps.TileEdge) bool {
	nRow, nCol := edge.Neighbor(row, col)
	anchor, ok := fixtureCovering(m, row, col)
	neighborAnchor, neighborOk := fixtureCovering(m, nRow, nCol)

	return ok && neighborOk && anchor == neighborAnchor
}
