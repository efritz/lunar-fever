package client

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// GameContext is what the systems of the running game work with: the world, and the window,
// input and camera through which the player sees and acts on it.
type GameContext struct {
	*window.Context
	*world.World

	// PathfindingComponentManager finds what an npc knows about where it is going.
	PathfindingComponentManager *npc.Components

	// Camera is the game's view of the base, and CameraDirector moves it on the game's
	// behalf (centering on the player) where the arrow keys move it on the player's.
	Camera         *camera.Camera
	CameraDirector *CameraDirector

	// Debug is true while the debug overlay is drawn: collider outlines, the rooms, the
	// portals between them and the graph they make, the navigation mesh and graph, and for
	// each npc its way through the rooms and the spots it has found blocked.
	Debug bool

	// ControllingRover is true while the movement keys drive the rover in place of the player.
	ControllingRover bool

	// InteractionMenu is the radial menu of what the player can do to the thing in their
	// reach. The world runs slowly while it is open.
	InteractionMenu *InteractionMenu

	// TireRotation is how far the rover's front tires are turned, in radians.
	TireRotation float32
}

func NewGameContext(engineCtx *window.Context, tileMap *maps.TileMap, base *navmesh.Base) *GameContext {
	camera := camera.NewCamera(constants.DisplayWidth, constants.DisplayHeight)
	w := world.New(tileMap, base)

	return &GameContext{
		Context: engineCtx,
		World:   w,

		PathfindingComponentManager: npc.NewComponents(w),

		Camera:         camera,
		CameraDirector: NewCameraDirector(camera),

		InteractionMenu: NewInteractionMenu(),
	}
}
