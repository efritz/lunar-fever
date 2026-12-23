package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/world"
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
	screens := menu.NewScreens(engineCtx, func(*window.Context, *menu.Screens) view.View { return nil })

	g := newGameplay(engineCtx, screens, openRoomLevel())
	g.updateSystemManager.Init()

	scene.Name, scene.Trigger = "scene", world.SceneTrigger{On: world.OnNewGame}
	g.AddScene(scene)

	return &sceneGame{Gameplay: g, engineCtx: engineCtx}
}

func (g *sceneGame) step() {
	g.Keyboard.Update()
	g.Update(constants.StepMs, g.engineCtx.ViewManager.NumViews() == 0)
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

// A prompt slows the world's clock by as much as the radial menu does while it is shown, and the
// clock goes at its speed again once it is gone.
func TestAPromptSlowsTheClockWhileItIsShown(t *testing.T) {
	g := newSceneGame(t, world.Scene{Type: world.ScenePrompt, Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "go", Ms: 400, Wait: true}}})
	g.step()
	require.True(t, g.SceneSlows())

	from := g.Clock()
	for range 40 {
		g.step()
	}
	assert.Equal(t, from+40*constants.StepMs/client.InteractionMenuSlowdown, g.Clock(), "slowed as under the radial menu")

	for g.SceneSlows() {
		g.step()
	}

	from = g.Clock()
	for range 10 {
		g.step()
	}
	assert.Equal(t, from+10*constants.StepMs, g.Clock(), "at speed once it ends")
}
