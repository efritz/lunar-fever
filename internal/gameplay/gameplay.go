package gameplay

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/common/math"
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

	updateSystemManager *system.Manager
	renderSystemManager *system.Manager

	updateMss     []int64
	updateMsTotal int64
	renderMss     []int64
	renderMsTotal int64
}

// setTransitionOnTime(250);

func NewGameplay(engineCtx *engine.Context) view.View {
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
	renderSystemManager.Add(maprender.NewBaseRenderSystem(engineCtx, tileMap, base, func() bool { return gameCtx.Debug }), 1)
	renderSystemManager.Add(NewScientistRenderSystem(gameCtx), 2)
	renderSystemManager.Add(NewRoverRenderSystem(gameCtx), 2)
	renderSystemManager.Add(NewPhysicsRenderSystem(gameCtx), 3)
	renderSystemManager.Add(NewDoorRenderSystem(gameCtx), 4)
	renderSystemManager.Add(NewInteractionRenderSystem(gameCtx), 5)
	renderSystemManager.Add(NewNpcMovementRenderSystem(gameCtx), 6)

	world.CreatePlayer(gameCtx.World, math.Vector{X: rendering.DisplayWidth - 200, Y: 400})
	for _, spawn := range npcSpawns {
		world.CreateScientist(gameCtx.World, spawn)
	}
	world.CreateRover(gameCtx.World, math.Vector{X: rendering.DisplayWidth / 4, Y: rendering.DisplayHeight / 4})
	world.CreateMapBodies(gameCtx.World)

	return &Gameplay{
		GameContext:         gameCtx,
		updateSystemManager: updateSystemManager,
		renderSystemManager: renderSystemManager,
	}
}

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

	return tileMap, []world.NpcSpawn{{Position: math.Vector{X: rendering.DisplayWidth - 100, Y: 300}}}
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

	g.updateMss = append(g.updateMss, elapsedMs)
	g.updateMsTotal += elapsedMs
	for g.updateMsTotal > 1000 {
		g.updateMsTotal -= g.updateMss[0]
		g.updateMss = g.updateMss[1:]
	}

	// Menu management
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		g.ViewManager.Add(menu.NewPauseMenu(g.Context, NewGameplay))
	}
	if g.Keyboard.IsKeyNewlyDown(glfw.KeyTab) {
		g.ViewManager.Add(menu.NewObjectiveMenu(g.Context))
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
	g.renderMss = append(g.renderMss, elapsedMs)
	g.renderMsTotal += elapsedMs
	for g.renderMsTotal > 1000 {
		g.renderMsTotal -= g.renderMss[0]
		g.renderMss = g.renderMss[1:]
	}

	g.SpriteBatch.SetViewMatrix(g.Camera.ViewMatrix())
	g.renderSystemManager.Process(elapsedMs)
	g.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
	g.renderBehaviorLetters()

	if g.Debug {
		g.Font.Printf(
			rendering.DisplayWidth-200,
			30,
			fmt.Sprintf("%d ups, %d fps", len(g.updateMss), len(g.renderMss)),
			rendering.WithTextScale(0.5),
			rendering.WithTextColor(rendering.Color{0, 0, 0, 1}),
		)
	}
}

// renderBehaviorLetters labels the badge that the scientist render system draws on each npc.
// Text is drawn in screen space, so the badge's position is projected through the camera.
func (g *Gameplay) renderBehaviorLetters() {
	x1, y1, x2, y2 := g.Camera.Bounds()
	scale := rendering.DisplayWidth / (x2 - x1)

	for _, entity := range g.NpcCollection.Entities() {
		physicsComponent, ok := g.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		pathfindingComponent, ok := g.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		if healthComponent, ok := g.HealthComponentManager.GetComponent(entity); ok && healthComponent.Health <= 0 {
			continue
		}

		x, y := behaviorBadgePosition(physicsComponent.Body.Position)
		if x+behaviorBadgeSize < x1 || x > x2 || y+behaviorBadgeSize < y1 || y > y2 {
			continue
		}

		// Text is placed by the left end of its baseline
		g.Font.Printf(
			(x+3-x1)*scale,
			(y+behaviorBadgeSize-3-y1)*scale,
			pathfindingComponent.Behavior.Letter(),
			rendering.WithTextScale(0.24*scale),
			rendering.WithTextColor(rendering.Black),
		)
	}
}

func (g *Gameplay) IsOverlay() bool {
	return false
}
