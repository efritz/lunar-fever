package level

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Level is somewhere to play: a tile map and where everything on it starts, in world units.
// The places are places on the map, and have nothing to do with the size of the window.
type Level struct {
	TileMap *maps.TileMap
	Player  math.Vector
	Rover   math.Vector
	Npcs    []npc.Spawn
	Objects []ObjectSpawn

	// NoRover is true for a level with no rover on it, and Rover then says nothing.
	NoRover bool
}

// ObjectSpawn is an object that a level starts with, and where it lies.
type ObjectSpawn struct {
	Kind     world.ObjectKind
	Position math.Vector
}

// Edited returns a level over a map saved from the editor, with what was placed on it
// there in the middle of its tile, in the order it was placed: the player, the rover, the
// npcs, and the charges. Nobody is on such a map who was not placed on it, so one without
// a rover has none, and one without an npc has nobody to kill. A game needs its player,
// so on a map without one the player starts where they do on the default map, wherever
// that turns out to be on the map that was drawn.
func Edited(tileMap *maps.TileMap, items *maps.Items) Level {
	level := Level{TileMap: tileMap, Player: defaultPlayerSpawn, NoRover: true}

	for _, item := range items.On(tileMap) {
		position := maps.TileCenter(item.Tile.Row, item.Tile.Col)

		switch item.Kind {
		case maps.ItemPlayer:
			level.Player = position
		case maps.ItemRover:
			level.Rover, level.NoRover = position, false
		case maps.ItemNpc:
			level.Npcs = append(level.Npcs, npc.Spawn{Position: position})
		case maps.ItemCharge:
			level.Objects = append(level.Objects, ObjectSpawn{Kind: world.ObjectCharge, Position: position})
		}
	}

	return level
}

// Populate creates everything a level places in the world made over its map: the player, the
// npcs, the rover if it has one, the bodies of the map itself, and the objects. They are created in that
// order, so that entities get the same ids on every run. The objects are last, so that a
// level with more or fewer of them gives everything else the ids it had.
func Populate(w *world.World, level Level) {
	world.CreatePlayer(w, level.Player)
	for _, spawn := range level.Npcs {
		npc.Create(w, spawn)
	}
	if !level.NoRover {
		world.CreateRover(w, level.Rover)
	}
	world.CreateMapBodies(w)
	for _, spawn := range level.Objects {
		world.CreateObject(w, spawn.Kind, spawn.Position)
	}
}
