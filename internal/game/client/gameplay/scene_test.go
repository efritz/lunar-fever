package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// menuFadeMs is longer than a menu takes to fade in or out.
const menuFadeMs = 1000

// sceneGame is a game over the open room that plays a scene from its first update, and opens
// its menus in a view manager that no window runs. step updates the game as the view manager
// would, with the focus only while no menu is up, and tap presses and lets go of a key over a
// step each.
type sceneGame struct {
	*Gameplay
	engineCtx *window.Context
}

func newSceneGame(t *testing.T, scene world.Scene) *sceneGame {
	t.Helper()

	engineCtx := clienttest.EngineContext()
	engineCtx.ViewManager = view.NewManager()
	screens := menu.NewScreens(engineCtx, func(*window.Context, *menu.Screens, bool) view.View { return nil })

	g := newGameplay(engineCtx, screens, openRoomLevel())
	g.updateSystemManager.Init()

	scene.Name, scene.Trigger = "scene", world.SceneTrigger{On: world.OnNewGame}
	g.AddScene(scene)

	return &sceneGame{Gameplay: g, engineCtx: engineCtx}
}

func (g *sceneGame) step() {
	g.Keyboard.Update()
	views := g.engineCtx.ViewManager.NumViews()
	g.Update(constants.StepMs, views == 0)

	// In the game this view is one of the manager's, so a view it opens is not updated in the same
	// pass: the key that opened it is not read by it
	if g.engineCtx.ViewManager.NumViews() > views {
		g.Keyboard.Update()
	}

	g.engineCtx.ViewManager.Update(menuFadeMs)
}

func (g *sceneGame) tap(key glfw.Key) {
	g.Keyboard.OnKeyChange(key, glfw.Press)
	g.step()
	g.Keyboard.OnKeyChange(key, glfw.Release)
	g.step()
}

// walk holds w down for a number of steps and returns how far the player went.
func (g *sceneGame) walk(steps int) float32 {
	physicsComponent, _ := g.PhysicsComponentManager.GetComponent(g.PlayerCollection.Entities()[0])
	from := physicsComponent.Body.Position

	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Press)
	for range steps {
		g.step()
	}
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Release)
	g.step()

	return physicsComponent.Body.Position.Sub(from).Len()
}

// longCutscene is a cutscene that only waits, long enough for a test to work through.
var longCutscene = world.Scene{Type: world.SceneCutscene, Steps: []world.SceneStep{{Do: world.DoWait, Ms: 60_000}}}

func TestACutsceneTakesTheWalkingKeysAndLeavesEscape(t *testing.T) {
	g := newSceneGame(t, longCutscene)
	g.step()
	require.True(t, g.SceneSkippable())

	assert.Less(t, g.walk(30), float32(1), "w does not walk the player in a cutscene")

	g.tap(glfw.KeyEscape)
	assert.Equal(t, 1, g.engineCtx.ViewManager.NumViews(), "escape still pauses")

	clock := g.Clock()
	g.step()
	assert.Equal(t, clock, g.Clock(), "and the world, with the scene, stands still under the pause menu")
}

// The pause menu's entries are Resume, then Skip scene while a cutscene runs.
func TestSkipSceneInThePauseMenuEndsTheCutsceneAndResumeDoesNot(t *testing.T) {
	g := newSceneGame(t, longCutscene)
	var ended []world.SceneEndedEvent
	g.SceneEnded.Subscribe(func(e world.SceneEndedEvent) { ended = append(ended, e) })
	g.step()

	g.tap(glfw.KeyEscape)
	require.Equal(t, 1, g.engineCtx.ViewManager.NumViews())
	g.tap(glfw.KeyEnter)
	g.step()
	require.Zero(t, g.engineCtx.ViewManager.NumViews(), "Resume closed the menu")
	g.step()
	assert.True(t, g.SceneSkippable(), "and left the cutscene running")
	assert.Empty(t, ended)

	g.tap(glfw.KeyEscape)
	require.Equal(t, 1, g.engineCtx.ViewManager.NumViews())
	g.tap(glfw.KeyDown)
	g.tap(glfw.KeyEnter)
	g.step()
	require.Zero(t, g.engineCtx.ViewManager.NumViews(), "Skip scene closed the menu")
	g.step()
	assert.False(t, g.SceneSkippable())
	assert.Equal(t, []world.SceneEndedEvent{{Scene: "scene", Skipped: true}}, ended)

	assert.Greater(t, g.walk(30), float32(10), "the keys are given back")
}

func TestABeatLeavesTheKeys(t *testing.T) {
	g := newSceneGame(t, world.Scene{Type: world.SceneBeat, Steps: []world.SceneStep{{Do: world.DoWait, Ms: 60_000}}})
	g.step()
	require.Len(t, g.Scenes.Running, 1)

	assert.Greater(t, g.walk(30), float32(10))
	for _, input := range []world.SceneInput{world.SceneInputWalk, world.SceneInputRadialMenu, world.SceneInputSwitchBody, world.SceneInputInventory, world.SceneInputLockerPanel} {
		assert.True(t, g.SceneAllows(input))
	}
}

// cameraScene holds the camera on a tile of the open room, eased to over 300 ms, and then waits.
func cameraScene(waitMs int64) world.Scene {
	return world.Scene{Type: world.SceneCutscene, Steps: []world.SceneStep{
		{Do: world.DoCamera, Tile: maps.Tile{Row: 5, Col: 10}, Ms: 300},
		{Do: world.DoWait, Ms: waitMs},
	}}
}

func (g *sceneGame) cameraCenter() math.Vector {
	return g.Camera.Bounds().Center()
}

func (g *sceneGame) playerCenter() math.Vector {
	physicsComponent, _ := g.PhysicsComponentManager.GetComponent(g.PlayerCollection.Entities()[0])
	return physicsComponent.Body.CoverBound().Center()
}

func TestACutsceneTakesTheCameraToItsTileAndEasesItBackWhenItEnds(t *testing.T) {
	g := newSceneGame(t, cameraScene(1000))
	tile := maps.TileCenter(5, 10)
	g.step()
	g.step()
	assert.Greater(t, g.cameraCenter().Sub(tile).Len(), float32(50), "the camera eases, and is not yet there")

	for range 400 / constants.StepMs {
		g.step()
	}
	assert.InDelta(t, 0, g.cameraCenter().Sub(tile).Len(), 1, "it is on the tile once the ease is over")

	for range 400 / constants.StepMs {
		g.step()
	}
	assert.InDelta(t, 0, g.cameraCenter().Sub(tile).Len(), 1, "and held there")

	for g.SceneSkippable() {
		g.step()
	}
	g.step()
	assert.Greater(t, g.cameraCenter().Sub(g.playerCenter()).Len(), float32(50), "the end eases back, and does not jump")

	for range 800 / constants.StepMs {
		g.step()
	}
	assert.InDelta(t, 0, g.cameraCenter().Sub(g.playerCenter()).Len(), 1, "it is on the player's body again")
}

func TestASkippedCutsceneGivesTheCameraBackAtOnce(t *testing.T) {
	g := newSceneGame(t, cameraScene(60_000))
	for range 600 / constants.StepMs {
		g.step()
	}
	require.InDelta(t, 0, g.cameraCenter().Sub(maps.TileCenter(5, 10)).Len(), 1)

	g.SkipScene()
	g.step()
	assert.InDelta(t, 0, g.cameraCenter().Sub(g.playerCenter()).Len(), 1, "on the player's body on the update of the skip")
}

// A new game from the main menu plays the scenes of its level, unless LUNAR_FEVER_SCENES is off,
// and any other game plays none.
func TestOnlyANewGamePlaysTheScenesOfItsLevel(t *testing.T) {
	t.Chdir(t.TempDir())

	scenesOf := func(newGame bool) int {
		engineCtx := clienttest.EngineContext()
		screens := menu.NewScreens(engineCtx, nil).Offline()
		g, ok := New(engineCtx, screens, newGame).(*Gameplay)
		require.True(t, ok)

		return len(g.Scenes.All)
	}

	assert.Equal(t, len(level.Default().Scenes), scenesOf(true), "a new game plays them")
	assert.Zero(t, scenesOf(false), "another game does not")

	t.Setenv(scenesEnvVar, "off")
	assert.Zero(t, scenesOf(true), "nor a new game with scenes off")
}

// Escape resumes from the pause menu, and the escape that does is not read again by the game, which
// would open the menu anew.
func TestEscapeInThePauseMenuResumesAndTheTutorialCanBeSkipped(t *testing.T) {
	g := newSceneGame(t, world.Scene{Type: world.ScenePrompt, Skippable: true, Steps: []world.SceneStep{{Do: world.DoLockDoors}, {Do: world.DoPrompt, Text: "go"}, {Do: world.DoWait, Ms: 60_000}}})
	var ended []world.SceneEndedEvent
	g.SceneEnded.Subscribe(func(e world.SceneEndedEvent) { ended = append(ended, e) })
	g.step()
	require.True(t, g.SceneSkippable(), "a skippable prompt is skippable from the pause menu")

	clock := g.Clock()
	g.tap(glfw.KeyEscape)
	require.Equal(t, 1, g.engineCtx.ViewManager.NumViews())
	assert.Equal(t, clock+constants.StepMs, g.Clock(), "the world stood still under the menu")

	g.tap(glfw.KeyEscape)
	g.step()
	assert.Zero(t, g.engineCtx.ViewManager.NumViews(), "escape resumed the game and did not open the menu again")
	assert.Empty(t, ended)

	g.tap(glfw.KeyEscape)
	g.tap(glfw.KeyDown)
	g.tap(glfw.KeyEnter)
	g.step()
	g.step()
	assert.Equal(t, []world.SceneEndedEvent{{Scene: "scene", Skipped: true}}, ended)
	assert.Empty(t, g.Scenes.LockedDoors)
}
