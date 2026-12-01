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
}

// ObjectSpawn is an object that a level starts with, and where it lies.
type ObjectSpawn struct {
	Kind     world.ObjectKind
	Position math.Vector
}

// Edited returns a level over a map saved from the editor, with the items that were placed
// on it in the middle of their tiles, in the order they were placed. Such a map says
// nothing of who is on it, so the player and the rover start where they do on the default
// map, with a single npc beside the player, wherever that turns out to be on the map that
// was drawn.
func Edited(tileMap *maps.TileMap, items *maps.Items) Level {
	var objects []ObjectSpawn
	for _, item := range items.On(tileMap) {
		objects = append(objects, ObjectSpawn{
			Kind:     objectKind(item.Kind),
			Position: maps.TileCenter(item.Tile.Row, item.Tile.Col),
		})
	}

	return Level{
		TileMap: tileMap,
		Player:  defaultPlayerSpawn,
		Rover:   defaultRoverSpawn,
		Npcs:    []npc.Spawn{{Position: math.Vector{X: 924, Y: 300}}},
		Objects: objects,
	}
}

// objectKind returns the kind of object that an item placed on a map is in the world.
// There is one kind of each today, the charge.
func objectKind(maps.ItemKind) world.ObjectKind {
	return world.ObjectCharge
}

// Populate creates everything a level places in the world made over its map: the player, the
// npcs, the rover, the bodies of the map itself, and the objects. They are created in that
// order, so that entities get the same ids on every run. The objects are last, so that a
// level with more or fewer of them gives everything else the ids it had.
func Populate(w *world.World, level Level) {
	world.CreatePlayer(w, level.Player)
	for _, spawn := range level.Npcs {
		npc.Create(w, spawn)
	}
	world.CreateRover(w, level.Rover)
	world.CreateMapBodies(w)
	for _, spawn := range level.Objects {
		world.CreateObject(w, spawn.Kind, spawn.Position)
	}
}
