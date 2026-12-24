package scene_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A skip drops the lines and the waits that are left and gives the cast the last errand left for
// it, so the npc walks to where the scene would have sent it; the scene that follows still starts.
func TestASkippedCutsceneGivesItsCastTheLastErrandLeft(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	actor := scene.AddNpc(maps.TileCenter(2, 2))
	opening := errandScene("opening")
	opening.Steps = append(opening.Steps, world.SceneStep{Do: world.DoErrand, Who: "a", Tile: maps.Tile{Row: 2, Col: 4}, Ms: 200, Wait: true})
	scene.World.AddScene(opening)
	scene.World.AddScene(world.Scene{
		Name: "after", Type: world.ScenePrompt, Trigger: world.SceneTrigger{On: world.OnSceneEnded, Scene: "opening"},
		Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "next"}, {Do: world.DoWait, Ms: 60_000}},
	})
	h := listen(scene.World)

	scene.Run(200)
	require.Equal(t, []string{"opening"}, h.started)
	require.True(t, scene.World.SceneSkippable())
	require.NotEmpty(t, scene.World.SceneLines())

	scene.World.SkipScene()
	scene.Run(constants.StepMs)

	require.Len(t, h.ended, 1)
	assert.Equal(t, world.SceneEndedEvent{Scene: "opening", Skipped: true}, h.ended[0])
	assert.False(t, scene.World.SceneSkippable())
	assert.False(t, scene.World.Scenes.SkipAsked)
	for _, line := range scene.World.SceneLines() {
		assert.NotEqual(t, "opening", line.Scene, "its lines went with it")
	}
	assert.True(t, npc.ErrandOf(scene.World, actor.Entity).Active(), "it was given the last errand")

	scene.Run(10_000)
	assert.Less(t, actor.Body().Position.Sub(maps.TileCenter(2, 4)).Len(), float32(constants.TileSize/2), "and walked to where the scene would have left it")
	assert.Equal(t, []string{"opening", "after"}, h.started, "the scene that follows a skipped one plays")
	assert.Equal(t, []string{"8 one", "208 next"}, h.lines, "the lines left were not said, and the prompt was")
}

// A skip asked for while only a beat runs skips nothing and is not kept for a later cutscene.
func TestASkipWithNoCutsceneDoesNothing(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	scene.AddNpc(maps.TileCenter(2, 2))
	scene.World.AddScene(world.Scene{
		Name: "beat", Type: world.SceneBeat, Trigger: world.SceneTrigger{On: world.OnNewGame},
		Cast:  []world.SceneCast{nearest},
		Steps: []world.SceneStep{{Do: world.DoSay, Who: "a", Text: "hello", Ms: 1_000, Wait: true}},
	})
	h := listen(scene.World)

	scene.Run(100)
	require.False(t, scene.World.SceneSkippable())
	scene.World.SkipScene()
	scene.Run(100)

	assert.Empty(t, h.ended)
	assert.False(t, scene.World.Scenes.SkipAsked)
}

func TestWhatEachTypeOfSceneLeavesThePlayer(t *testing.T) {
	inputs := []world.SceneInput{world.SceneInputWalk, world.SceneInputRadialMenu, world.SceneInputSwitchBody, world.SceneInputInventory, world.SceneInputLockerPanel}

	for _, tc := range []struct {
		name  string
		scene world.Scene
		left  []world.SceneInput
	}{
		{"cutscene", world.Scene{Type: world.SceneCutscene, Steps: []world.SceneStep{{Do: world.DoWait, Ms: 1_000}}}, nil},
		{"beat", world.Scene{Type: world.SceneBeat, Steps: []world.SceneStep{{Do: world.DoWait, Ms: 1_000}}}, inputs},
		{"prompt", world.Scene{Type: world.ScenePrompt, Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "go", Ms: 1_000, Wait: true}}}, inputs},
		{"narrowed prompt", world.Scene{Type: world.ScenePrompt, Allow: []world.SceneInput{world.SceneInputWalk}, Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "walk", Ms: 1_000, Wait: true}}}, []world.SceneInput{world.SceneInputWalk}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scene := worldtest.NewTestMapScene()
			tc.scene.Name, tc.scene.Trigger = tc.name, world.SceneTrigger{On: world.OnNewGame}
			scene.World.AddScene(tc.scene)

			for _, input := range inputs {
				assert.True(t, scene.World.SceneAllows(input), "before it starts")
			}

			scene.Run(100)
			require.Len(t, scene.World.Scenes.Running, 1)
			for _, input := range inputs {
				assert.Equal(t, contains(tc.left, input), scene.World.SceneAllows(input), "input %d", input)
			}

			scene.Run(2_000)
			require.Empty(t, scene.World.Scenes.Running)
			for _, input := range inputs {
				assert.True(t, scene.World.SceneAllows(input), "after it ends")
			}
		})
	}
}

// A prompt with no time is shown until its scene ends.
func TestAPromptWithNoTimeIsShownUntilItsSceneEnds(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	scene.World.AddScene(world.Scene{
		Name: "tutorial", Type: world.ScenePrompt, Trigger: world.SceneTrigger{On: world.OnNewGame},
		Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "go"}, {Do: world.DoWait, Ms: 3_000}},
	})

	scene.Run(2_500)
	require.Len(t, scene.World.SceneLines(), 1)
	assert.True(t, scene.World.SceneLines()[0].Held)

	scene.Run(1_000)
	assert.Empty(t, scene.World.SceneLines())
}

func contains(inputs []world.SceneInput, input world.SceneInput) bool {
	for _, in := range inputs {
		if in == input {
			return true
		}
	}

	return false
}

func TestLockedDoorsOnlyTheOnesThatWereNotLockedAreGivenBack(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	scene.World.AddScene(world.Scene{
		Name: "lock", Type: world.ScenePrompt, Skippable: true, Trigger: world.SceneTrigger{On: world.OnNewGame},
		Steps: []world.SceneStep{{Do: world.DoLockDoors}, {Do: world.DoWait, Ms: 60_000}},
	})

	scene.Run(200)
	locked := scene.World.AnyDoorLocked()
	scene.World.SkipScene()
	scene.Run(200)

	assert.False(t, scene.World.AnyDoorLocked(), "a skip gives them back (they were locked: %v)", locked)
	assert.Empty(t, scene.World.Scenes.LockedDoors)
}
