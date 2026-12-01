package edits

import "github.com/efritz/lunar-fever/internal/game/maps"

// An item is not part of the tile map, so these edits change the items they are given and
// leave the tiles alone. The map they are asked about says where an item can lie.

// AddItem places an item of a kind on a tile. It applies where an item can lie
// (TileMap.CanHoldItem) and none of the items lies already.
func AddItem(items *maps.Items, kind maps.ItemKind) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			_, taken := items.At(row, col)
			return only(m.CanHoldItem(row, col) && !taken, row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return &itemCommand{items: items, item: maps.Item{Kind: kind, Tile: maps.Tile{row, col}}}
		},
	}
}

// RemoveItem takes away the item on a tile, where one can be seen to lie.
func RemoveItem(items *maps.Items) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			_, taken := items.At(row, col)
			return only(m.CanHoldItem(row, col) && taken, row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			// The item to remove is whichever is there when the command is executed
			return &itemCommand{items: items, item: maps.Item{Tile: maps.Tile{row, col}}, remove: true}
		},
	}
}

// itemCommand places an item, or takes away the one on its tile. Undoing one is doing the
// other. An item that is put back is the last of the items, wherever it was among them.
type itemCommand struct {
	items  *maps.Items
	item   maps.Item
	remove bool
}

func (c *itemCommand) Execute() {
	if !c.remove {
		c.items.Place(c.item)
	} else if removed, ok := c.items.Remove(c.item.Tile.Row, c.item.Tile.Col); ok {
		c.item = removed
	}
}

func (c *itemCommand) Unexecute() {
	if c.remove {
		c.items.Place(c.item)
	} else {
		c.items.Remove(c.item.Tile.Row, c.item.Tile.Col)
	}
}
