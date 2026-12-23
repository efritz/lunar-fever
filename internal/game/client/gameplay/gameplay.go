package gameplay

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/controls"
	"github.com/efritz/lunar-fever/internal/game/client/debug"
	"github.com/efritz/lunar-fever/internal/game/client/effects"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/client/sound"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type Gameplay struct {
	*client.GameContext

	screens             *menu.Screens
	updateSystemManager *system.Manager

	// console is the REPL that opens on the backtick. The systems that run and draw it hold
	// it too, and the tests read from the game whether it is open.
	console *debug.Console

	// sceneSystemManager draws the world, from the ground up, into the scene target, and
	// distortionSystemManager the effects that move it into the distortion buffer. The
	// composite draws the first over the window moved by the second. overlaySystemManager
	// draws what is laid over the world through the camera, on the window, and
	// interfaceSystemManager what is laid over that in the space of the window.
	sceneSystemManager      *system.Manager
	distortionSystemManager *system.Manager
	overlaySystemManager    *system.Manager
	interfaceSystemManager  *system.Manager
	composite               *effects.Composite
	shockwaves              *effects.Shockwaves

	// ended is how the game ended, which the world announces in the update it ends in, and
	// is Playing until then. endShown says that the panel of the end is up.
	ended    world.Outcome
	endShown bool

	// slowedCarryMs is the time not yet handed to the world while it runs slowly, less
	// than a millisecond of the world's time.
	slowedCarryMs int64
}

// setTransitionOnTime(250);

// New returns a new game, which opens its menus from the given screens. It plays the
// map saved from the editor if there is one. If that map cannot be read, it returns the main
// menu, which says why in its notices. A new game (the main menu's Play) plays the scenes of the
// level, unless LUNAR_FEVER_SCENES is off.
func New(engineCtx *window.Context, screens *menu.Screens, newGame bool) view.View {
	played, mapName, err := loadLevel()
	if err != nil {
		screens.Report(err)
		return screens.MainMenu()
	}
	played.PlayScenes = newGame && os.Getenv(scenesEnvVar) != "off"

	return newGameplayOn(engineCtx, screens, played, mapName)
}

// scenesEnvVar, set to off, has a new game play no scene: no opening and no tutorial.
const scenesEnvVar = "LUNAR_FEVER_SCENES"

// defaultMapEnvVar selects the default level even when a map has been saved from the editor.
const defaultMapEnvVar = "LUNAR_FEVER_MAP"

// tuningEnvVar names a file of numbers that tune the world, which the game lays over the
// defaults and reads again whenever the file changes (debug.NewTuningReloadSystem). It is
// for development: with it unset, which is how a player runs the game, no file is read.
const tuningEnvVar = "LUNAR_FEVER_TUNING"

// loadLevel returns the level over the map saved from the editor. If there is no such map,
// or the default one is asked for, it returns the default level. A saved map that cannot be
// read is an error and not the default level: the player asked for their map. Nothing else
// in the game reads the map file or the environment to decide what is played. The map it
// returns is which of the two it is, as play stats say it.
func loadLevel() (level.Level, playstats.Map, error) {
	if os.Getenv(defaultMapEnvVar) == "default" {
		return level.Default(), playstats.MapBuiltin, nil
	}

	tileMap, items, found, err := savedmap.Read()
	if err != nil {
		return level.Level{}, "", err
	}
	if !found {
		return level.Default(), playstats.MapBuiltin, nil
	}

	return level.Edited(tileMap, items), playstats.MapSaved, nil
}

// newGameplay returns a game over a level of the built-in map: its world, the systems that
// update and draw it, and everything the level places in it.
func newGameplay(engineCtx *window.Context, screens *menu.Screens, played level.Level) *Gameplay {
	return newGameplayOn(engineCtx, screens, played, playstats.MapBuiltin)
}

// newGameplayOn returns a game over a level, whose play stats say it is played on mapName. A
// game with no screens, as in a test, keeps no play stats.
func newGameplayOn(engineCtx *window.Context, screens *menu.Screens, played level.Level, mapName playstats.Map) *Gameplay {
	base := navmesh.Construct(played.TileMap)
	gameCtx := client.NewGameContext(engineCtx, played.TileMap, base)
	shockwaves := effects.NewShockwaves(gameCtx)
	console := debug.NewConsole()

	var stats *playstats.StatsSystem
	if screens != nil {
		stats = playstats.NewStatsSystem(gameCtx.World, screens.PlayStats(), mapName)
		console.SetPlayStats(stats)
	}

	g := &Gameplay{
		GameContext:             gameCtx,
		screens:                 screens,
		updateSystemManager:     newUpdateSystems(gameCtx, console, os.Getenv(tuningEnvVar), stats),
		sceneSystemManager:      newSceneSystems(gameCtx),
		distortionSystemManager: newDistortionSystems(gameCtx, shockwaves),
		overlaySystemManager:    newOverlaySystems(gameCtx),
		interfaceSystemManager:  newInterfaceSystems(gameCtx, console),
		composite:               effects.NewComposite(gameCtx),
		shockwaves:              shockwaves,
		console:                 console,
	}

	gameCtx.GameWon.Subscribe(func(world.GameWonEvent) { g.ended = world.Won })
	gameCtx.GameLost.Subscribe(func(world.GameLostEvent) { g.ended = world.Lost })

	for _, problem := range level.Populate(gameCtx.World, played) {
		fmt.Fprintln(os.Stderr, "lunar-fever:", problem)
	}

	return g
}

// newUpdateSystems returns what runs on every update: the systems of the world, with the
// systems that turn the keyboard and mouse into what the player does in the place the world
// leaves for them, then the camera, the reload of a file of tuning if one was named, the
// sounds, and the play stats if the game keeps them.
func newUpdateSystems(gameCtx *client.GameContext, console *debug.Console, tuningPath string, stats *playstats.StatsSystem) *system.Manager {
	manager := system.NewManager()
	systems.Add(
		manager,
		gameCtx.World,
		controls.NewPlayerMovementSystem(gameCtx),
		controls.NewRoverMovementSystem(gameCtx),
		controls.NewCameraMovementSystem(gameCtx),
		controls.NewCameraFollowSystem(gameCtx),
		controls.NewInteractionSystem(gameCtx),
		controls.NewHostSwitchSystem(gameCtx),
		controls.NewInventoryDragSystem(gameCtx),
		controls.NewLockerPanelSystem(gameCtx),
		controls.NewDamageKeySystem(gameCtx),
		controls.NewPoisonKeySystem(gameCtx),
		controls.NewNpcCommandSystem(gameCtx),
		debug.NewConsoleSystem(gameCtx, console),
		debug.NewBreachKeySystem(gameCtx),
		debug.NewBreachFeedbackSystem(gameCtx),
	)
	manager.Add(gameCtx.CameraDirector, 0)

	if tuningPath != "" {
		manager.Add(debug.NewTuningReloadSystem(gameCtx, console, tuningPath), 0)
	}

	// Last, to hear everything that the update did. The world announces what is heard, and
	// the simulator, which has no one to hear it, does not build this.
	manager.Add(sound.NewCueSystem(gameCtx), 0)
	manager.Add(sound.NewAlarmSystem(gameCtx), 0)

	// Last of all, so that a sample counts everything the update did
	if stats != nil {
		manager.Add(stats, 0)
	}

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
	manager.Add(maprender.NewBaseRenderSystem(gameCtx.Context, gameCtx.Camera, gameCtx.Sprites, gameCtx.TileMap, base, debugging), 1)
	manager.Add(render.NewVentRenderSystem(gameCtx), 2)
	manager.Add(render.NewDoorSwitchRenderSystem(gameCtx), 2)
	manager.Add(debug.NewRoomTintRenderSystem(gameCtx), 2)
	manager.Add(debug.NewPressureFlowRenderSystem(gameCtx), 2)
	manager.Add(render.NewSetPieceRenderSystem(gameCtx), 3)
	manager.Add(render.NewObjectRenderSystem(gameCtx), 3)
	manager.Add(render.NewScientistRenderSystem(gameCtx), 3)
	manager.Add(render.NewRobotRenderSystem(gameCtx), 3)
	manager.Add(render.NewRoverRenderSystem(gameCtx), 3)
	manager.Add(effects.NewDust(gameCtx), 4)
	manager.Add(effects.NewSparks(gameCtx), 4)
	manager.Add(debug.NewPhysicsRenderSystem(gameCtx), 4)
	manager.Add(render.NewDoorRenderSystem(gameCtx), 5)

	return manager
}

// newDistortionSystems returns the effects that move the picture of the world, which draw how
// far each part of it is to move and not what it looks like.
func newDistortionSystems(gameCtx *client.GameContext, shockwaves *effects.Shockwaves) *system.Manager {
	manager := system.NewManager()
	manager.Add(shockwaves, 0)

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
	manager.Add(render.NewNpcOverlayRenderSystem(gameCtx), 9)
	manager.Add(render.NewSwitchMarkerRenderSystem(gameCtx), 9)
	manager.Add(render.NewInfectionRenderSystem(gameCtx), 9)
	manager.Add(render.NewSuspicionRenderSystem(gameCtx), 9)
	manager.Add(debug.NewSuspicionRenderSystem(gameCtx), 9)
	manager.Add(render.NewSceneLineRenderSystem(gameCtx), 9)
	manager.Add(render.NewInteractionMenuRenderSystem(gameCtx), 10)

	return manager
}

// newInterfaceSystems returns what draws the interface of a frame over the world. These
// are drawn in the space of the window, after everything that is drawn through the camera.
func newInterfaceSystems(gameCtx *client.GameContext, console *debug.Console) *system.Manager {
	manager := system.NewManager()
	manager.Add(render.NewHealthHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewInventoryHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewObjectiveHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewTerminalHudRenderSystem(gameCtx), 0)
	manager.Add(render.NewLockerPanelRenderSystem(gameCtx), 0)
	manager.Add(render.NewScenePromptRenderSystem(gameCtx), 0)
	manager.Add(debug.NewConsoleRenderSystem(gameCtx, console), 1)

	return manager
}

func (g *Gameplay) Init() {
	g.updateSystemManager.Init()
	g.sceneSystemManager.Init()
	g.distortionSystemManager.Init()
	g.overlaySystemManager.Init()
	g.interfaceSystemManager.Init()
}

func (g *Gameplay) Exit() {
	g.updateSystemManager.Exit()
	g.sceneSystemManager.Exit()
	g.distortionSystemManager.Exit()
	g.overlaySystemManager.Exit()
	g.interfaceSystemManager.Exit()
	g.composite.Exit()
}

func (g *Gameplay) Update(elapsedMs int64, hasFocus bool) {
	// A view above this one that is not an overlay, such as the pause menu, takes the focus.
	// The game stands still beneath it, and the keys pressed there are not meant for it.
	if !hasFocus {
		// The key that held the interaction menu open may be let go while a menu is up,
		// which is not a choice from it.
		if g.GameContext != nil {
			g.InteractionMenu.Close()
			g.SlotPanel.Close()
		}

		return
	}

	// Menu management
	// Escape shuts the panel of a locker's slots when one is open, and is not also the pause
	// menu's: the panel's system reads it later in this update.
	// While a cutscene runs, the pause menu offers to skip it.
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) && !g.SlotPanel.Open() {
		var skip func()
		if g.SceneSkippable() {
			skip = g.SkipScene
		}

		g.ViewManager.Add(g.screens.PauseMenu(skip))
	}
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyTab) {
		g.ViewManager.Add(g.screens.ObjectiveMenu(g.Hosts, func() (string, bool) { return world.PatientZero(g.World) }))
	}

	// Hide the debug overlay, or show what of it was last up
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyP) {
		g.Debug.Toggle()
	}

	// The world runs slowly while the interaction menu is open, to give the player time to
	// choose from it. The remainder of the division is carried, as updates may be a
	// millisecond long and each would otherwise round to none or to all of it. Every system
	// still runs on every update, so no key is missed, and an update may then be told of
	// no time: it moves nothing, which every system takes in its stride. A prompt of a scene
	// slows it by as much, while it is shown.
	if g.InteractionMenu.Open() || g.SceneSlows() {
		g.slowedCarryMs += elapsedMs
		elapsedMs = g.slowedCarryMs / client.InteractionMenuSlowdown
		g.slowedCarryMs %= client.InteractionMenuSlowdown
	}

	g.updateSystemManager.Process(elapsedMs)
	g.Updates++

	// The panel of the end takes the focus, so that the world stands still beneath it as it
	// does beneath the pause menu. It is opened here and not by the announcement, which is
	// made in the middle of an update.
	if g.ended != world.Playing && !g.endShown {
		g.endShown = true
		if g.screens != nil {
			g.ViewManager.Add(g.screens.EndMenu(g.ended))
		}
	}
}

func (g *Gameplay) Render(elapsedMs int64) {
	if err := g.composite.Render(elapsedMs, g.sceneSystemManager, g.distortionSystemManager, !g.shockwaves.Active()); err != nil {
		g.Fail(err)
		return
	}

	g.SpriteBatch.SetViewMatrix(g.Camera.ViewMatrix())
	g.overlaySystemManager.Process(elapsedMs)
	g.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
	g.interfaceSystemManager.Process(elapsedMs)
}

func (g *Gameplay) IsOverlay() bool {
	return false
}
