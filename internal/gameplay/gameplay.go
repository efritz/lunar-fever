package gameplay

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/loader"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/maprender"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/gameplay/menu"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/go-gl/glfw/v3.2/glfw"
)

type Gameplay struct {
	*GameContext

	screens             *menu.Screens
	updateSystemManager *system.Manager
	renderSystemManager *system.Manager

	// updates and renders count the updates and frames of the last second, for the debug
	// overlay.
	updates rateWindow
	renders rateWindow
}

// rateWindow counts how many times something happened in the last second.
type rateWindow struct {
	elapsedMss []int64
	totalMs    int64
}

// Add records one more, elapsedMs after the last, and forgets those more than a second old.
func (w *rateWindow) Add(elapsedMs int64) {
	w.elapsedMss = append(w.elapsedMss, elapsedMs)
	w.totalMs += elapsedMs

	for w.totalMs > 1000 {
		w.totalMs -= w.elapsedMss[0]
		w.elapsedMss = w.elapsedMss[1:]
	}
}

// Count returns how many were recorded in the last second.
func (w *rateWindow) Count() int {
	return len(w.elapsedMss)
}

// setTransitionOnTime(250);

// NewGameplay returns a new game, which opens its menus from the given screens.
func NewGameplay(engineCtx *engine.Context, screens *menu.Screens) view.View {
	tileMap, npcSpawns := loadLevel()
	base := navmesh.Construct(tileMap)

	gameCtx := NewGameContext(engineCtx, tileMap, base)

	updateSystemManager := system.NewManager()
	world.AddSystems(
		updateSystemManager,
		gameCtx.World,
		NewPlayerMovementSystem(gameCtx),
		NewRoverMovementSystem(gameCtx),
		NewCameraMovementSystem(gameCtx),
		NewInteractionSystem(gameCtx),
		NewDamageKeySystem(gameCtx),
		NewNpcCommandSystem(gameCtx),
	)
	updateSystemManager.Add(gameCtx.CameraDirector, 0)

	renderSystemManager := system.NewManager()
	renderSystemManager.Add(NewRegolithRenderSystem(gameCtx), 0)
	renderSystemManager.Add(maprender.NewBaseRenderSystem(engineCtx, gameCtx.Camera, tileMap, base, func() bool { return gameCtx.Debug }), 1)
	renderSystemManager.Add(NewScientistRenderSystem(gameCtx), 2)
	renderSystemManager.Add(NewRoverRenderSystem(gameCtx), 2)
	renderSystemManager.Add(NewPhysicsRenderSystem(gameCtx), 3)
	renderSystemManager.Add(NewDoorRenderSystem(gameCtx), 4)
	renderSystemManager.Add(NewInteractionRenderSystem(gameCtx), 5)
	renderSystemManager.Add(NewNpcMovementRenderSystem(gameCtx), 6)
	renderSystemManager.Add(NewBehaviorBadgeRenderSystem(gameCtx), 7)

	world.CreatePlayer(gameCtx.World, playerSpawn)
	for _, spawn := range npcSpawns {
		world.CreateScientist(gameCtx.World, spawn)
	}
	world.CreateRover(gameCtx.World, roverSpawn)
	world.CreateMapBodies(gameCtx.World)

	return &Gameplay{
		GameContext:         gameCtx,
		screens:             screens,
		updateSystemManager: updateSystemManager,
		renderSystemManager: renderSystemManager,
	}
}

// Where the player, the rover, and the npc of a map saved from the editor start, in world
// units. They are places on the map, and have nothing to do with the size of the window.
var (
	playerSpawn       = math.Vector{X: 824, Y: 400}
	roverSpawn        = math.Vector{X: 256, Y: 144}
	editedMapNpcSpawn = math.Vector{X: 924, Y: 300}
)

// defaultMapEnvVar selects the default map even when a map has been saved from the editor.
const defaultMapEnvVar = "LUNAR_FEVER_MAP"

// loadLevel returns the map saved from the editor along with a single npc. If there is no
// such map, or the default one is asked for, it returns the default map and its npcs.
func loadLevel() (*maps.TileMap, []world.NpcSpawn) {
	if os.Getenv(defaultMapEnvVar) == "default" {
		return world.NewDefaultTileMap(), world.DefaultNpcSpawns()
	}

	tileMap, err := loader.ReadTileMap()
	if err != nil {
		if !os.IsNotExist(err) {
			panic(err)
		}

		return world.NewDefaultTileMap(), world.DefaultNpcSpawns()
	}

	return tileMap, []world.NpcSpawn{{Position: editedMapNpcSpawn}}
}

func (g *Gameplay) Init() {
	g.updateSystemManager.Init()
	g.renderSystemManager.Init()
}

func (g *Gameplay) Exit() {
	g.updateSystemManager.Exit()
	g.renderSystemManager.Exit()
}

func (g *Gameplay) Update(elapsedMs int64, hasFocus bool) {
	// A view above this one that is not an overlay, such as the pause menu, takes the focus.
	// The game stands still beneath it, and the keys pressed there are not meant for it.
	if !hasFocus {
		return
	}

	g.updates.Add(elapsedMs)

	// Menu management
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		g.ViewManager.Add(g.screens.PauseMenu())
	}
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyTab) {
		g.ViewManager.Add(g.screens.ObjectiveMenu())
	}

	// Center on player
	if g.Keyboard.IsKeyNewlyDown(glfw.KeySpace) {
		for _, entity := range g.PlayerCollection.Entities() {
			component, ok := g.GameContext.PhysicsComponentManager.GetComponent(entity)
			if !ok {
				continue
			}

			x1, y1, x2, y2 := component.Body.CoverBound()
			g.GameContext.CameraDirector.LookAt(x1+(x2-x1)/2, y1+(y2-y1)/2, 1000)
		}
	}

	// Explosion camera
	// if g.Keyboard.IsKeyNewlyDown(glfw.KeyP) {
	// 	g.director.AddShake(5)
	// }

	// Toggle debug flag
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyP) {
		g.Debug = !g.Debug
	}

	g.updateSystemManager.Process(elapsedMs)
}

func (g *Gameplay) Render(elapsedMs int64) {
	g.renders.Add(elapsedMs)

	g.SpriteBatch.SetViewMatrix(g.Camera.ViewMatrix())
	g.renderSystemManager.Process(elapsedMs)
	g.SpriteBatch.SetViewMatrix(math.IdentityMatrix)

	if g.Debug {
		g.Font.Printf(
			constants.DisplayWidth-200,
			30,
			fmt.Sprintf("%d ups, %d fps", g.updates.Count(), g.renders.Count()),
			rendering.WithTextScale(0.5),
			rendering.WithTextColor(rendering.Color{0, 0, 0, 1}),
		)
	}
}

func (g *Gameplay) IsOverlay() bool {
	return false
}
