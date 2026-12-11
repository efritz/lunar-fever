package editor

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/edits"
)

// tool is one of the editor's tools, and holds everything the editor knows of it: what the
// toolbar and status bar say of it, what it does to the map, where on a tile it does it, and
// how its button is drawn. Adding a tool is adding one to tools.
type tool struct {
	name string
	hint string

	// edits returns what the tool does on a map with the given items: one edit where
	// there is nothing of its kind, and one that takes that back where there is. The items
	// are not part of the tile map, so an edit that places one, or that asks whether one
	// is in its way, is made of them.
	edits func(items *maps.Items) edits.Toggle

	// edge is the edge of a tile that the tool acts on, or nil if it acts on the whole of
	// the tile. A tool with an edge picks the tile whose edge is nearest the mouse, and has
	// that edge highlighted.
	edge *maps.TileEdge

	// refusal says why the tool does not apply to a tile that has nothing of its kind on it, or
	// is nil for a tool that always says nothing. The status bar says it, so that a click that
	// does nothing is not silent.
	refusal func(tileMap *maps.TileMap, items *maps.Items, row, col int) error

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
		name: "Floor",
		hint: "Drag over empty space to add floor, or over floor with nothing on it to remove it",
		edits: func(items *maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddFloor(), Remove: edits.RemoveFloor(items)}
		},
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconFloorColor)
		},
	},
	{
		name: "Vertical wall",
		hint: "Click the edge between two floor tiles to add or remove a wall",
		edits: func(*maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddWall(maps.EastEdge), Remove: edits.RemoveWall(maps.EastEdge)}
		},
		edge: on(maps.EastEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x+iconBarOffset(size), y, iconBar, size, iconWallColor)
		},
	},
	{
		name: "Horizontal wall",
		hint: "Click the edge between two floor tiles to add or remove a wall",
		edits: func(*maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddWall(maps.SouthEdge), Remove: edits.RemoveWall(maps.SouthEdge)}
		},
		edge: on(maps.SouthEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x, y+iconBarOffset(size), size, iconBar, iconWallColor)
		},
	},
	{
		name: "Vertical door",
		hint: "Click a wall to make it a door, or a door to make it a wall",
		edits: func(*maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddDoor(maps.EastEdge), Remove: edits.RemoveDoor(maps.EastEdge)}
		},
		edge: on(maps.EastEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x+iconBarOffset(size), y, iconBar, size, iconWallColor)
			fill(x+iconBarOffset(size), y+size/4, iconBar, size/2, iconDoorColor)
		},
	},
	{
		name: "Horizontal door",
		hint: "Click a wall to make it a door, or a door to make it a wall",
		edits: func(*maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddDoor(maps.SouthEdge), Remove: edits.RemoveDoor(maps.SouthEdge)}
		},
		edge: on(maps.SouthEdge),
		icon: func(fill fillRect, x, y, size float32) {
			fill(x, y, size, size, iconGroundColor)
			fill(x, y+iconBarOffset(size), size, iconBar, iconWallColor)
			fill(x+size/4, y+iconBarOffset(size), size/2, iconBar, iconDoorColor)
		},
	},
	fixtureTool(maps.FixtureBench, "Bench", "bench"),
	itemTool(maps.ItemCharge, "Charge", "Click floor to place a charge in the middle of the tile, or a charge to remove it"),
	itemTool(maps.ItemPlayer, "Player", "Click floor for the player to start there, or the player's start to remove it"),
	itemTool(maps.ItemNpc, "Npc", "Click floor to place an npc, or an npc to remove it"),
	newRoverTool(),
	itemTool(maps.ItemPatient, "Patient", "Click floor to place an infected npc, or an infected npc to remove it"),
	itemTool(maps.ItemRobot, "Robot", "Click floor to place a robot vacuum, which cleans room after room and flees the infected, or a robot to remove it"),
	itemTool(maps.ItemAirLock, "Air lock", "Click floor of a room between two doors to make it an air lock, or its marker to remove it"),
	itemTool(maps.ItemSwitch, "Switch", "Click floor beside a doorway to place its switch, which opens and closes it, or a switch to remove it"),
	itemTool(maps.ItemVent, "Vent", "Click floor to place the end of a vent, which joins the earliest end with none. Click an end to remove it"),
	itemTool(maps.ItemSurface, "Surface", "Click floor of a room with a hole in its hull to make it the surface, which starts with no air, or its marker to remove it"),
	itemTool(maps.ItemCase, "Case", "Click floor to place a sample case, or a case to remove it"),
	itemTool(maps.ItemBadge, "Badge", "Click floor to place a badge, which names the role of whoever carries it, or a badge to remove it"),
	itemTool(maps.ItemKeycard, "Keycard", "Click floor to place a keycard, which opens any air lock door for whoever carries it, or a keycard to remove it"),
	itemTool(maps.ItemSuit, "Suit", "Click floor to place a space suit, which a body takes, puts on, and seals, or a suit to remove it"),
	itemTool(maps.ItemCanister, "Canister", "Click floor to place a canister of air for a suit, or a canister to remove it"),
	itemTool(maps.ItemCrate, "Freight crate", "Click floor to place a crate, which is pushed along the floor and loaded into a rover, or a crate to remove it"),
	itemTool(maps.ItemLocker, "Receiving locker", "Click floor to place a receiving locker, which holds what is put in it, or a receiving locker to remove it"),
	itemTool(maps.ItemRack, "Suit rack", "Click floor to place a rack of suits, which starts with a suit hung on it and holds suits and nothing else, or a rack to remove it"),
	itemTool(maps.ItemTerminal, "Terminal", "Click floor to place a terminal, which lists the roles of the base and where each goes, or a terminal to remove it"),
	itemTool(maps.ItemAlarm, "Alarm", "Click floor beside a wall to place an alarm, a button on the wall that a wary npc walks to and presses, or an alarm to remove it"),
	fixtureTool(maps.FixtureChair, "Chair", "chair"),
	fixtureTool(maps.FixtureGiantThing, "Giant thing", "giant thing"),
	fixtureTool(maps.FixtureCrate, "Crate", "crate"),
	fixtureTool(maps.FixtureLocker, "Locker", "locker"),
	fixtureTool(maps.FixtureConsole, "Console", "console"),
	fixtureTool(maps.FixtureTable, "Table", "table"),
	itemTool(maps.ItemRoverDoor, "Rover door", "Click floor beside a doorway to make the whole doorway a rover door, wide enough for a rover and worked from its switch, or its marker to remove it"),
}

// fixtureTool returns the tool that places a fixture, with its top left corner on the tile
// clicked, and takes away one of that kind, by the tile of its top left corner. Its button is
// a shape of the size of the fixture on a tile of floor. The name is of the tool and the noun
// is what its hint calls the fixture.
func fixtureTool(bit maps.FixtureBit, name, noun string) *tool {
	fixture := maps.Fixtures[bit]

	return &tool{
		name: name,
		hint: "Click floor to place a " + noun + ", or the top left of a " + noun + " to remove it",
		edits: func(items *maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddFixture(fixture, items), Remove: edits.RemoveFixture(fixture)}
		},
		icon: func(fill fillRect, x, y, size float32) {
			// A tile is half the button, so that the largest fixture fills it.
			w, h := size*float32(fixture.TileWidth)/2-4, size*float32(fixture.TileHeight)/2-4
			fill(x, y, size, size, iconGroundColor)
			fill(x+(size-w)/2, y+(size-h)/2, w, h, iconFixtureColor)
		},
	}
}

// itemTool returns the tool that places an item of a kind in the middle of a tile and takes
// one of that kind away. Its button is the item, as the map shows it, on a tile of floor.
func itemTool(kind maps.ItemKind, name, hint string) *tool {
	return &tool{
		name: name,
		hint: hint,
		edits: func(items *maps.Items) edits.Toggle {
			return edits.Toggle{Add: edits.AddItem(items, kind), Remove: edits.RemoveItem(items, kind)}
		},
		icon: func(fill fillRect, x, y, size float32) {
			inner := size * itemSize(kind) / tileSize
			fill(x, y, size, size, iconFloorColor)
			fill(x+(size-inner)/2, y+(size-inner)/2, inner, inner, maprender.ItemColor(kind))
		},
	}
}

// newRoverTool is the tool that parks a rover, which is refused where its body of 3.4 tiles by
// 3.8 would not be clear of the walls and fixtures around the tile, and says why.
func newRoverTool() *tool {
	rover := itemTool(maps.ItemRover, "Rover", "Click floor with room for a rover (3.4 tiles by 3.8 around the tile) to park one there, or a rover to remove it")
	rover.refusal = edits.RoverRefusal

	return rover
}

// itemSize returns the width and height an item of a kind is drawn with on the map: about
// that of its body in the game, and no more than a tile.
func itemSize(kind maps.ItemKind) float32 {
	switch kind {
	case maps.ItemPlayer, maps.ItemNpc, maps.ItemPatient:
		return 2 * constants.AgentApothem
	case maps.ItemRobot:
		return 2 * constants.RobotApothem
	case maps.ItemRover:
		return tileSize - 8
	case maps.ItemAirLock, maps.ItemRoverDoor, maps.ItemVent, maps.ItemSwitch, maps.ItemSurface, maps.ItemLocker, maps.ItemRack, maps.ItemTerminal, maps.ItemAlarm:
		return tileSize / 2
	default:
		return 16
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
