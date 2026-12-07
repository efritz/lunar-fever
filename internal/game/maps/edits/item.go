package edits

import "github.com/efritz/lunar-fever/internal/game/maps"

// An item is not part of the tile map, so these edits change the items they are given and
// leave the tiles alone. The map they are asked about says where an item can be.

// AddItem places an item of a kind on a tile. It applies where an item can be
// (TileMap.CanHoldItem) and none of the items is already. Of a kind that a map has one of
// (ItemKind.Single), the one placed before is taken away: placing it again moves it. Of a
// kind that links (ItemKind.Links), the item is joined to the first of its kind that is
// loose, if there is one, so that ends placed one after the other are joined in pairs. A rover
// applies only where its body is clear of walls, fixtures, and the rovers placed (RoverRefusal).
func AddItem(items *maps.Items, kind maps.ItemKind) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			_, taken := items.At(row, col)
			if kind == maps.ItemRover && RoverRefusal(m, items, row, col) != nil {
				return nil
			}

			return only(m.CanHoldItem(row, col) && !taken, row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return &addItemCommand{items: items, item: maps.Item{Kind: kind, Tile: maps.Tile{row, col}}}
		},
	}
}

// RemoveItem takes away the item of a kind on a tile. An item of another kind is left to
// the tool that places it.
func RemoveItem(items *maps.Items, kind maps.ItemKind) Edit {
	return Edit{
		affected: func(m *maps.TileMap, row, col int) []maps.Tile {
			item, taken := items.At(row, col)
			return only(taken && item.Kind == kind, row, col)
		},
		command: func(m *maps.TileMap, row, col int) Command {
			return &removeItemCommand{items: items, tile: maps.Tile{row, col}}
		},
	}
}

// addItemCommand places an item, in place of the one of its kind if a map has one of that
// kind, and joined to the first loose one of its kind if it links. An item that undoing puts
// back is the last of the items, wherever it was among them.
type addItemCommand struct {
	items *maps.Items
	item  maps.Item

	// moved is the item of the same kind that this one took the place of.
	moved    maps.Item
	hasMoved bool
}

func (c *addItemCommand) Execute() {
	c.hasMoved = false
	if c.item.Kind.Single() {
		if other, ok := c.items.Of(c.item.Kind); ok {
			c.moved, c.hasMoved = c.items.Remove(other.Tile.Row, other.Tile.Col)
		}
	}

	// The one to join is found before the item is placed, so that it is not itself.
	partner, join := c.items.FirstLoose(c.item.Kind)
	if c.items.Place(c.item) && join {
		c.items.Join(partner.Tile, c.item.Tile)
	}
}

func (c *addItemCommand) Unexecute() {
	c.items.Remove(c.item.Tile.Row, c.item.Tile.Col)

	if c.hasMoved {
		c.items.Place(c.moved)
	}
}

// removeItemCommand takes away the item on a tile, whichever is there when it is executed.
type removeItemCommand struct {
	items *maps.Items
	tile  maps.Tile

	removed    maps.Item
	hasRemoved bool
}

func (c *removeItemCommand) Execute() {
	c.removed, c.hasRemoved = c.items.Remove(c.tile.Row, c.tile.Col)
}

func (c *removeItemCommand) Unexecute() {
	if c.hasRemoved {
		c.items.Place(c.removed)
	}
}

// RoverRefusal returns why a rover is not placed on a tile, which is the tile map's reason that
// its body does not fit there (TileMap.RoverClearance) given the rovers already placed, and nil
// where it is. The editor says it in its status bar.
func RoverRefusal(m *maps.TileMap, items *maps.Items, row, col int) error {
	var others []maps.Tile
	for _, item := range items.All() {
		if item.Kind == maps.ItemRover {
			others = append(others, item.Tile)
		}
	}

	return m.RoverClearance(row, col, others)
}
