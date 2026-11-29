package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// Level is somewhere to play: a tile map and where everything on it starts, in world units.
// The places are places on the map, and have nothing to do with the size of the window.
type Level struct {
	TileMap *maps.TileMap
	Player  math.Vector
	Rover   math.Vector
	Npcs    []NpcSpawn
}

// NpcSpawn is where an npc starts and how it deals with the bodies in its way.
type NpcSpawn struct {
	Position math.Vector
	Behavior NpcBehavior
}

// EditedLevel returns a level over a map saved from the editor. Such a map says nothing of
// who is on it, so the player and the rover start where they do on the default map, with a
// single npc beside the player, wherever that turns out to be on the map that was drawn.
func EditedLevel(tileMap *maps.TileMap) Level {
	return Level{
		TileMap: tileMap,
		Player:  defaultPlayerSpawn,
		Rover:   defaultRoverSpawn,
		Npcs:    []NpcSpawn{{Position: math.Vector{X: 924, Y: 300}}},
	}
}

// Populate creates everything a level places in the world made over its map: the player, the
// npcs, the rover, and the bodies of the map itself. They are created in that order, so that
// entities get the same ids on every run.
func Populate(w *World, level Level) {
	CreatePlayer(w, level.Player)
	for _, spawn := range level.Npcs {
		CreateScientist(w, spawn)
	}
	CreateRover(w, level.Rover)
	CreateMapBodies(w)
}
