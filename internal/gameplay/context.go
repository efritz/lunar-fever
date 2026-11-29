package gameplay

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
)

// GameContext is what the systems of the running game work with: the world, and the window,
// input and camera through which the player sees and acts on it.
type GameContext struct {
	*engine.Context
	*world.World

	// Camera is the game's view of the base, and CameraDirector moves it on the game's
	// behalf (centering on the player) where the arrow keys move it on the player's.
	Camera         *camera.Camera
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
	camera := camera.NewCamera(constants.DisplayWidth, constants.DisplayHeight)

	return &GameContext{
		Context:        engineCtx,
		World:          world.New(tileMap, base),
		Camera:         camera,
		CameraDirector: NewCameraDirector(camera),
	}
}
