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
}

// Edited returns a level over a map saved from the editor. Such a map says nothing of
// who is on it, so the player and the rover start where they do on the default map, with a
// single npc beside the player, wherever that turns out to be on the map that was drawn.
func Edited(tileMap *maps.TileMap) Level {
	return Level{
		TileMap: tileMap,
		Player:  defaultPlayerSpawn,
		Rover:   defaultRoverSpawn,
		Npcs:    []npc.Spawn{{Position: math.Vector{X: 924, Y: 300}}},
	}
}

// Populate creates everything a level places in the world made over its map: the player, the
// npcs, the rover, and the bodies of the map itself. They are created in that order, so that
// entities get the same ids on every run.
func Populate(w *world.World, level Level) {
	world.CreatePlayer(w, level.Player)
	for _, spawn := range level.Npcs {
		npc.Create(w, spawn)
	}
	world.CreateRover(w, level.Rover)
	world.CreateMapBodies(w)
}
