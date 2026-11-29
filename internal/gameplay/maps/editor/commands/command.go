// Package commands holds the edits the map editor can make to a tile map, each of which can
// be undone.
package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// Command is one edit made at one tile, which can be taken back.
type Command interface {
	Execute()
	Unexecute()
}

// TileIndex names a tile by its row and column.
type TileIndex struct {
	Row int
	Col int
}

// Edit is a kind of change the editor can make to a map: adding floor, turning a wall into a
// door. It says where on a map the change applies and makes the command that applies it
// there. The edits are AddFloor, RemoveFloor, the four that change an edge (AddWall,
// RemoveWall, AddDoor, RemoveDoor), AddFixture, and RemoveFixture.
type Edit struct {
	affected func(m *maps.TileMap, row, col int) []TileIndex
	command  func(m *maps.TileMap, row, col int) Command
}

// Affected returns the tiles the edit would change if it were made at a tile, which is what
// the editor highlights. It returns none where the edit does not apply.
func (e Edit) Affected(m *maps.TileMap, row, col int) []TileIndex {
	return e.affected(m, row, col)
}

// Command returns the command that makes the edit at a tile.
func (e Edit) Command(m *maps.TileMap, row, col int) Command {
	return e.command(m, row, col)
}
