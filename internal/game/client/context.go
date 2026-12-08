package client

import (
	"math/rand"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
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

	// Sprites is what the game draws, found in the atlas when the game was made. It is nil
	// where there is no window and so no atlas, which nothing draws in.
	Sprites *sprites.Set

	// Camera is the game's view of the base, and CameraDirector moves it on the game's
	// behalf (centering on the player) where the arrow keys move it on the player's.
	Camera         *camera.Camera
	CameraDirector *CameraDirector

	// Debug is which displays of the debug overlay are drawn. Each is shown and hidden on
	// its own from the console that the backtick opens (debug.NewConsoleSystem), and p
	// shows and hides them together.
	Debug DebugOverlay

	// Reach is what the player could work at, looked for once for each update.
	Reach Reach

	// Updates counts the updates the game has run, so that what is worked out from the world
	// for the interface once an update, and not on every frame, can tell that it is out of
	// date.
	Updates uint64

	// InteractionMenu is the radial menu of what the player can do to the thing in their
	// reach. The world runs slowly while it is open.
	InteractionMenu *InteractionMenu

	// SlotPanel is the panel of the slots of the locker the player is working at, opened by a
	// key. The world runs at its own pace while it is open.
	SlotPanel *SlotPanel

	// Drag is the object that the player holds with the mouse to move it between the places of
	// the inventory and of a locker or the cargo of a rover.
	Drag *InventoryDrag
}

func NewGameContext(engineCtx *window.Context, tileMap *maps.TileMap, base *navmesh.Base) *GameContext {
	camera := camera.NewCamera(constants.DisplayWidth, constants.DisplayHeight)
	// The game is not the same twice: the motes draw on a source that is seeded from the
	// shared one, as the camera shake does.
	w := world.New(tileMap, base, world.WithSeed(rand.Int63()))

	var spriteSet *sprites.Set
	if engineCtx.Atlas != nil {
		spriteSet = sprites.Load(engineCtx.Atlas)
	}

	return &GameContext{
		Context: engineCtx,
		World:   w,
		Sprites: spriteSet,

		PathfindingComponentManager: npc.NewComponents(w),

		Camera:         camera,
		CameraDirector: NewCameraDirector(camera),

		InteractionMenu: NewInteractionMenu(),
		SlotPanel:       &SlotPanel{},
		Drag:            &InventoryDrag{},
	}
}
