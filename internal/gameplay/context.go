package gameplay

import (
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
)

// GameContext is what the systems of the running game work with: the world, and the window,
// input and camera through which the player sees and acts on it.
type GameContext struct {
	*engine.Context
	*world.World

	CameraDirector *CameraDirector

	// Debug is true while the debug overlay is drawn: collider outlines, the navigation mesh
	// and graph, and the spots npcs have found blocked.
	Debug bool

	// ControllingRover is true while the movement keys drive the rover in place of the player.
	ControllingRover bool

	// TireRotation is how far the rover's front tires are turned, in radians.
	TireRotation float32
}

func NewGameContext(engineCtx *engine.Context, tileMap *maps.TileMap, base *navmesh.Base) *GameContext {
	return &GameContext{
		Context:        engineCtx,
		World:          world.New(tileMap, base),
		CameraDirector: &CameraDirector{Context: engineCtx},
	}
}
