package gameplay

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/controls"
	"github.com/efritz/lunar-fever/internal/game/client/debug"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/client/sound"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type Gameplay struct {
	*client.GameContext

	screens             *menu.Screens
	updateSystemManager *system.Manager

	// sceneSystemManager draws the world, from the ground up, into the scene target, which a
	// pass then draws to the window. overlaySystemManager draws what is laid over the world
	// through the camera, on the window, and interfaceSystemManager what is laid over that in
	// the space of the window.
	sceneSystemManager     *system.Manager
	overlaySystemManager   *system.Manager
	interfaceSystemManager *system.Manager

	// scene is what the world is drawn into. It is made on the first frame: building a game
	// is not done on the game's thread, and a target needs the window.
	scene *rendering.Target

	// updates and renders count the updates and frames of the last second, for the debug
	// overlay.
	updates rateWindow
	renders rateWindow

	// slowedCarryMs is the time not yet handed to the world while it runs slowly, less
	// than a millisecond of the world's time.
	slowedCarryMs int64
}

// rateWindow counts how many times something happened in the last second.
//
// It is added to on every update and every frame, so what it remembers is held in a ring
// that is allocated again only when a second holds more than it ever has.
type rateWindow struct {
	elapsedMss []int64 // a ring: the oldest is at head, and count of them are in use
	head       int
	count      int
	totalMs    int64
}

// Add records one more, elapsedMs after the last, and forgets those more than a second old.
func (w *rateWindow) Add(elapsedMs int64) {
	if w.count == len(w.elapsedMss) {
		w.grow()
	}

	w.elapsedMss[(w.head+w.count)%len(w.elapsedMss)] = elapsedMs
	w.count++
	w.totalMs += elapsedMs

	for w.totalMs > 1000 {
		w.totalMs -= w.elapsedMss[w.head]
		w.head = (w.head + 1) % len(w.elapsedMss)
		w.count--
	}
}

// grow doubles the ring, moving the oldest to its start.
func (w *rateWindow) grow() {
	elapsedMss := make([]int64, max(64, 2*len(w.elapsedMss)))
	n := copy(elapsedMss, w.elapsedMss[w.head:])
	copy(elapsedMss[n:], w.elapsedMss[:w.head])

	w.elapsedMss, w.head = elapsedMss, 0
}

// Count returns how many were recorded in the last second.
func (w *rateWindow) Count() int {
	return w.count
}

// setTransitionOnTime(250);

// New returns a new game, which opens its menus from the given screens. It plays the
// map saved from the editor if there is one. If that map cannot be read, it returns a view
// that ends the game with the error. The debug commands typed in the terminal are run by
// the game: a nil terminal is one nothing is typed in.
func New(engineCtx *window.Context, screens *menu.Screens, terminal *debug.Terminal) view.View {
	played, err := loadLevel()
	if err != nil {
		return &unplayable{engineCtx: engineCtx, err: err}
	}

	return newGameplay(engineCtx, screens, terminal, played)
}

// defaultMapEnvVar selects the default level even when a map has been saved from the editor.
const defaultMapEnvVar = "LUNAR_FEVER_MAP"

// loadLevel returns the level over the map saved from the editor. If there is no such map,
// or the default one is asked for, it returns the default level. A saved map that cannot be
// read is an error and not the default level: the player asked for their map. Nothing else
// in the game reads the map file or the environment to decide what is played.
func loadLevel() (level.Level, error) {
	if os.Getenv(defaultMapEnvVar) == "default" {
		return level.Default(), nil
	}

	tileMap, items, found, err := savedmap.Read()
	if err != nil {
		return level.Level{}, err
	}
	if !found {
		return level.Default(), nil
	}

	return level.Edited(tileMap, items), nil
}

// unplayable is the view of a game whose level could not be loaded. A game is built off
// the game's thread while a spinner turns (menu.Load), where it can neither return an
// error nor end the game, so the failure waits here for Init, which runs on the game's
// thread and ends the game with it. Nothing is updated or drawn after that.
type unplayable struct {
	engineCtx *window.Context
	err       error
}

func (v *unplayable) Init()              { v.engineCtx.Fail(v.err) }
func (v *unplayable) Exit()              {}
func (v *unplayable) Update(int64, bool) {}
func (v *unplayable) Render(int64)       {}
func (v *unplayable) IsOverlay() bool    { return false }

// newGameplay returns a game over a level: its world, the systems that update and draw it,
// and everything the level places in it.
func newGameplay(engineCtx *window.Context, screens *menu.Screens, terminal *debug.Terminal, played level.Level) *Gameplay {
	base := navmesh.Construct(played.TileMap)
	gameCtx := client.NewGameContext(engineCtx, played.TileMap, base)

	g := &Gameplay{
		GameContext:            gameCtx,
		screens:                screens,
		updateSystemManager:    newUpdateSystems(gameCtx, terminal),
		sceneSystemManager:     newSceneSystems(gameCtx),
		overlaySystemManager:   newOverlaySystems(gameCtx),
		interfaceSystemManager: newInterfaceSystems(gameCtx),
	}

	level.Populate(gameCtx.World, played)
	return g
}

// newUpdateSystems returns what runs on every update: the systems of the world, with the
// systems that turn the keyboard and mouse into what the player does in the place the world
// leaves for them, then the camera, and then the sounds.
func newUpdateSystems(gameCtx *client.GameContext, terminal *debug.Terminal) *system.Manager {
	manager := system.NewManager()
	systems.Add(
		manager,
		gameCtx.World,
		controls.NewPlayerMovementSystem(gameCtx),
		controls.NewRoverMovementSystem(gameCtx),
		controls.NewCameraMovementSystem(gameCtx),
		controls.NewInteractionSystem(gameCtx),
		controls.NewDropKeySystem(gameCtx),
		controls.NewDamageKeySystem(gameCtx),
		controls.NewNpcCommandSystem(gameCtx),
		debug.NewConsoleSystem(gameCtx, terminal),
		debug.NewBreachKeySystem(gameCtx),
		debug.NewBreachFeedbackSystem(gameCtx),
	)
	manager.Add(gameCtx.CameraDirector, 0)

	// Last, to hear everything that the update did. The world announces what is heard, and
	// the simulator, which has no one to hear it, does not build this.
	manager.Add(sound.NewCueSystem(gameCtx), 0)

	return manager
}

// newSceneSystems returns what draws the world, from the ground up. These are drawn into a
// target of their own and then to the window, which is where the picture of the world can be
// moved, tinted, or blurred before what is laid over it is drawn.
func newSceneSystems(gameCtx *client.GameContext) *system.Manager {
	// The mesh is asked of the world on every frame: a breach puts a new one in its place.
	base := func() *navmesh.Base { return gameCtx.Base }
	debugging := func() bool { return gameCtx.Debug.Shows(client.DebugNavmesh) }

	manager := system.NewManager()
	manager.Add(render.NewRegolithRenderSystem(gameCtx), 0)
	manager.Add(maprender.NewBaseRenderSystem(gameCtx.Context, gameCtx.Camera, gameCtx.TileMap, base, debugging), 1)
	manager.Add(debug.NewRoomTintRenderSystem(gameCtx), 2)
	manager.Add(debug.NewPressureFlowRenderSystem(gameCtx), 2)
	manager.Add(render.NewObjectRenderSystem(gameCtx), 3)
	manager.Add(render.NewScientistRenderSystem(gameCtx), 3)
	manager.Add(render.NewRoverRenderSystem(gameCtx), 3)
	manager.Add(debug.NewPhysicsRenderSystem(gameCtx), 4)
	manager.Add(render.NewDoorRenderSystem(gameCtx), 5)

	return manager
}

// newOverlaySystems returns what is drawn through the camera over the picture of the world,
// which no effect on the world moves: prompts, labels, bars, and the radial menu. Their
// layers go on from those of the scene, so that the order of all of them is one list.
func newOverlaySystems(gameCtx *client.GameContext) *system.Manager {
	manager := system.NewManager()
	manager.Add(render.NewInteractionRenderSystem(gameCtx), 6)
	manager.Add(debug.NewRoomLabelRenderSystem(gameCtx), 7)
	manager.Add(debug.NewRoomGraphRenderSystem(gameCtx), 7)
	manager.Add(debug.NewBreachTargetRenderSystem(gameCtx), 7)
	manager.Add(debug.NewBurstHoleRenderSystem(gameCtx), 7)
	manager.Add(debug.NewNpcRoomRouteRenderSystem(gameCtx), 8)
	manager.Add(debug.NewNpcMovementRenderSystem(gameCtx), 8)
	manager.Add(debug.NewPressureForceRenderSystem(gameCtx), 8)
	manager.Add(render.NewNpcHealthRenderSystem(gameCtx), 9)
	manager.Add(render.NewBehaviorBadgeRenderSystem(gameCtx), 9)
	manager.Add(render.NewInteractionMenuRenderSystem(gameCtx), 10)

	return manager
}

// newInterfaceSystems returns what draws the interface of a frame over the world. These
// are drawn in the space of the window, after everything that is drawn through the camera.
func newInterfaceSystems(gameCtx *client.GameContext) *system.Manager {
	manager := system.NewManager()
	manager.Add(render.NewHealthHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewInventoryHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewObjectiveHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewControlsHudRenderSystem(gameCtx), 0)

	return manager
}

func (g *Gameplay) Init() {
	g.updateSystemManager.Init()
	g.sceneSystemManager.Init()
	g.overlaySystemManager.Init()
	g.interfaceSystemManager.Init()
}

func (g *Gameplay) Exit() {
	g.updateSystemManager.Exit()
	g.sceneSystemManager.Exit()
	g.overlaySystemManager.Exit()
	g.interfaceSystemManager.Exit()

	if g.scene != nil {
		g.scene.Delete()
		g.scene = nil
	}
}

func (g *Gameplay) Update(elapsedMs int64, hasFocus bool) {
	// A view above this one that is not an overlay, such as the pause menu, takes the focus.
	// The game stands still beneath it, and the keys pressed there are not meant for it.
	if !hasFocus {
		// The key that held the interaction menu open may be let go while a menu is up,
		// which is not a choice from it.
		if g.GameContext != nil {
			g.InteractionMenu.Close()
		}

		return
	}

	g.updates.Add(elapsedMs)

	// Menu management
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		g.ViewManager.Add(g.screens.PauseMenu())
	}
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyTab) {
		g.ViewManager.Add(g.screens.ObjectiveMenu(g.Objective))
	}

	// Center on player
	if g.Keyboard.IsKeyNewlyDown(glfw.KeySpace) {
		for _, entity := range g.PlayerCollection.Entities() {
			component, ok := g.GameContext.PhysicsComponentManager.GetComponent(entity)
			if !ok {
				continue
			}

			center := component.Body.CoverBound().Center()
			g.GameContext.CameraDirector.LookAt(center.X, center.Y, 1000)
		}
	}

	// Hide the debug overlay, or show what of it was last up
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyP) {
		g.Debug.Toggle()
	}

	// The world runs slowly while the interaction menu is open, to give the player time to
	// choose from it. The remainder of the division is carried, as updates may be a
	// millisecond long and each would otherwise round to none or to all of it. Every system
	// still runs on every update, so no key is missed, and an update may then be told of
	// no time: it moves nothing, which every system takes in its stride.
	if g.InteractionMenu.Open() {
		g.slowedCarryMs += elapsedMs
		elapsedMs = g.slowedCarryMs / client.InteractionMenuSlowdown
		g.slowedCarryMs %= client.InteractionMenuSlowdown
	}

	g.updateSystemManager.Process(elapsedMs)
}

func (g *Gameplay) Render(elapsedMs int64) {
	g.renders.Add(elapsedMs)

	g.renderScene(elapsedMs)

	g.SpriteBatch.SetViewMatrix(g.Camera.ViewMatrix())
	g.overlaySystemManager.Process(elapsedMs)
	g.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
	g.interfaceSystemManager.Process(elapsedMs)

	if g.Debug.Shows(client.DebugRates) {
		g.Font.Printf(
			constants.DisplayWidth-200,
			30,
			fmt.Sprintf("%d ups, %d fps", g.updates.Count(), g.renders.Count()),
			rendering.WithTextScale(0.5),
			rendering.WithTextColor(rendering.Color{0, 0, 0, 1}),
		)
	}
}

// renderScene draws the world into the scene target and then the target over the window,
// whole and as it is. Everything that is to change the picture of the world does so between
// the two, and nothing does yet: what the window shows is what drawing the world straight to
// it showed, to the pixel.
func (g *Gameplay) renderScene(elapsedMs int64) {
	if g.scene == nil {
		scene, err := rendering.NewTarget(g.FramebufferWidth, g.FramebufferHeight, rendering.TargetRGBA8)
		if err != nil {
			g.Fail(fmt.Errorf("scene target: %w", err))
			return
		}

		g.scene = scene
	}

	drawing := telemetry.Start("scene")
	g.Targets.Push(g.scene)
	rendering.Clear(rendering.Color{})
	g.SpriteBatch.SetViewMatrix(g.Camera.ViewMatrix())
	g.sceneSystemManager.Process(elapsedMs)
	g.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
	g.Targets.Pop()
	drawing.End()

	composite := telemetry.Start("composite")
	g.SpriteBatch.Begin()
	g.SpriteBatch.SetBlendMode(rendering.BlendOpaque)
	g.SpriteBatch.DrawFullscreen(g.scene.Texture())
	g.SpriteBatch.End()
	composite.End()
}

func (g *Gameplay) IsOverlay() bool {
	return false
}
