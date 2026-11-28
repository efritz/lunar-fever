package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// snapshotCommand is an edit to a tile map that can be undone. It keeps the bits that the
// tiles it may change had before the edit, and puts them back to undo it. Every command in
// this package is one of these: what sets them apart is the edit they make and the tiles
// that edit can touch.
type snapshotCommand struct {
	m *maps.TileMap

	// touched returns the tiles that the edit may change. It is asked when the edit is made,
	// as for some edits that depends on what is on the map by then.
	touched func() []TileIndex
	apply   func()

	tiles  []TileIndex
	backup []int64
}

func newSnapshotCommand(m *maps.TileMap, touched func() []TileIndex, apply func()) MapCommand {
	return &snapshotCommand{m: m, touched: touched, apply: apply}
}

func (c *snapshotCommand) Execute() {
	c.tiles = c.touched()
	c.backup = c.backup[:0]
	for _, tile := range c.tiles {
		c.backup = append(c.backup, c.m.GetBits(tile.Row, tile.Col))
	}

	c.apply()
}

func (c *snapshotCommand) Unexecute() {
	for i, tile := range c.tiles {
		c.m.SetBits(tile.Row, tile.Col, c.backup[i])
	}
}

// tiles returns a function that returns the given tiles, for an edit that always touches
// the same ones.
func tiles(tiles ...TileIndex) func() []TileIndex {
	return func() []TileIndex { return tiles }
}

// only returns the tile at (row, col) if a command applies there, and nothing if not.
func only(applies bool, row, col int) []TileIndex {
	if applies {
		return []TileIndex{{row, col}}
	}

	return nil
}
