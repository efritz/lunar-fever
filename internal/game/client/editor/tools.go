package editor

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/edits"
)

// tool is one of the editor's tools, and holds everything the editor knows of it: what the
// toolbar and status bar say of it, what it does to the map, where on a tile it does it, and
// how its button is drawn. Adding a tool is adding one to tools.
type tool struct {
	name string
	hint string

	// edits are what the tool does: one edit where there is nothing of its kind, and one
	// that takes that back where there is.
	edits edits.Toggle

	// itemEdits are what the tool does if it places an item, which is not part of the tile
	// map: its edits are made of the items of the map being edited. A tool has these or
	// edits (toggle).
	itemEdits func(items *maps.Items) edits.Toggle

	// edge is the edge of a tile that the tool acts on, or nil if it acts on the whole of
	// the tile. A tool with an edge picks the tile whose edge is nearest the mouse, and has
	// that edge highlighted.
	edge *maps.TileEdge

	// icon draws the tool's button within the square of the given size at (x, y).
	icon func(fill fillRect, x, y, size float32)
}

// fillRect draws a rectangle of one color.
type fillRect func(x, y, w, h float32, color rendering.Color)

// tools lists every tool of the editor, in the order of their buttons on the toolbar from
// top to bottom. A tool is selected by clicking its button or by pressing its number, which
// is its place in this list counted from one.
var tools = []*tool{
	{
		name:  "Floor",
		hint:  "Drag over empty space to add floor, or over floor to remove it",
		edits: edits.Toggle{Add: edits.AddFloor(), Remove: edits.RemoveFloor()},
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconFloorColor)
		},
	},
	{
		name:  "Vertical wall",
		hint:  "Click the edge between two floor tiles to add or remove a wall",
		edits: edits.Toggle{Add: edits.AddWall(maps.EastEdge), Remove: edits.RemoveWall(maps.EastEdge)},
		edge:  on(maps.EastEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x+iconBarOffset(size), y, iconBar, size, iconWallColor)
		},
	},
	{
		name:  "Horizontal wall",
		hint:  "Click the edge between two floor tiles to add or remove a wall",
		edits: edits.Toggle{Add: edits.AddWall(maps.SouthEdge), Remove: edits.RemoveWall(maps.SouthEdge)},
		edge:  on(maps.SouthEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x, y+iconBarOffset(size), size, iconBar, iconWallColor)
		},
	},
	{
		name:  "Vertical door",
		hint:  "Click a wall to make it a door, or a door to make it a wall",
		edits: edits.Toggle{Add: edits.AddDoor(maps.EastEdge), Remove: edits.RemoveDoor(maps.EastEdge)},
		edge:  on(maps.EastEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x+iconBarOffset(size), y, iconBar, size, iconWallColor)
			fill(x+iconBarOffset(size), y+size/4, iconBar, size/2, iconDoorColor)
		},
	},
	{
		name:  "Horizontal door",
		hint:  "Click a wall to make it a door, or a door to make it a wall",
		edits: edits.Toggle{Add: edits.AddDoor(maps.SouthEdge), Remove: edits.RemoveDoor(maps.SouthEdge)},
		edge:  on(maps.SouthEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x, y+iconBarOffset(size), size, iconBar, iconWallColor)
			fill(x+size/4, y+iconBarOffset(size), size/2, iconBar, iconDoorColor)
		},
	},
	{
		name:  "Fixture",
		hint:  "Click floor to place a bench, or the top of a bench to remove it",
		edits: edits.Toggle{Add: edits.AddFixture(maps.Fixtures[maps.FixtureBench]), Remove: edits.RemoveFixture()},
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x+size/4, y+2, size/2, size-4, iconFixtureColor)
		},
	},
	{
		name: "Charge",
		hint: "Click floor to place a charge in the middle of the tile, or a charge to remove it",
		itemEdits: func(items *maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddItem(items, maps.ItemCharge), Remove: edits.RemoveItem(items)}
		},
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconFloorColor)
			fill(x+size/3, y+size/3, size/3, size/3, itemColor(maps.ItemCharge))
		},
	},
}

// toggle returns the pair of edits the tool makes on a map with the given items.
func (t *tool) toggle(items *maps.Items) edits.Toggle {
	if t.itemEdits != nil {
		return t.itemEdits(items)
	}

	return t.edits
}

// itemSize is the width and height an item is drawn with on the map, which is that of its
// body in the game.
const itemSize = float32(16)

// itemColor returns the color an item of a kind is drawn in, on the map and on the button
// of its tool. The charge has the color it has in the game.
func itemColor(kind maps.ItemKind) rendering.Color {
	switch kind {
	case maps.ItemCharge:
		return rendering.Color{0.95, 0.55, 0.1, 1}
	default:
		return rendering.Color{0.7, 0.7, 0.7, 1}
	}
}

// on returns the edge a wall or door tool acts on.
func on(edge maps.TileEdge) *maps.TileEdge {
	return &edge
}

// Each icon is a floor tile with the piece that the tool places drawn over it. A wall is a
// bar of this thickness across the middle of the tile.
const iconBar = float32(4)

// iconBarOffset returns how far into an icon of the given size the bar of a wall begins.
func iconBarOffset(size float32) float32 {
	return (size - iconBar) / 2
}

// target returns the tile that the tool acts on for a mouse at the given position on the
// map. A wall or door sits on the east or south edge of its tile, so a tool with an edge
// picks the tile whose edge is nearest to the mouse rather than the tile under it.
func (t *tool) target(mx, my float32) (x, y int) {
	if t.edge != nil {
		switch *t.edge {
		case maps.EastEdge:
			mx -= tileSize / 2
		case maps.SouthEdge:
			my -= tileSize / 2
		}
	}

	tile := maps.TileAt(math.Vector{X: mx, Y: my})
	return tile.Col, tile.Row
}

// highlight returns the bounds, in map coordinates, of what the tool acts on in the given
// tile: the edge for a wall or door, and the whole tile otherwise.
func (t *tool) highlight(row, col int) (x, y, w, h float32) {
	const edgeSize = float32(16)
	x, y = float32(col)*tileSize, float32(row)*tileSize

	if t.edge != nil {
		switch *t.edge {
		case maps.EastEdge:
			return x + tileSize - edgeSize/2, y, edgeSize, tileSize
		case maps.SouthEdge:
			return x, y + tileSize - edgeSize/2, tileSize, edgeSize
		}
	}

	return x, y, tileSize, tileSize
}
