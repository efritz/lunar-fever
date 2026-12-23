package scene_test

import (
	"fmt"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// heard is what a world announced of its scenes, each with the clock it was announced at.
type heard struct {
	lines   []string
	started []string
	ended   []world.SceneEndedEvent
	all     []string
}

func listen(ctx *world.World) *heard {
	h := &heard{}

	ctx.SceneStarted.Subscribe(func(e world.SceneStartedEvent) {
		h.started = append(h.started, e.Scene)
		h.all = append(h.all, fmt.Sprintf("%d started %s", ctx.Clock(), e.Scene))
	})
	ctx.SceneStepped.Subscribe(func(e world.SceneSteppedEvent) {
		h.all = append(h.all, fmt.Sprintf("%d stepped %s %d", ctx.Clock(), e.Scene, e.Step))
	})
	ctx.SceneLine.Subscribe(func(e world.SceneLineEvent) {
		h.lines = append(h.lines, fmt.Sprintf("%d %s", ctx.Clock(), e.Text))
		h.all = append(h.all, fmt.Sprintf("%d line %s", ctx.Clock(), e.Text))
	})
	ctx.SceneEnded.Subscribe(func(e world.SceneEndedEvent) {
		h.ended = append(h.ended, e)
		h.all = append(h.all, fmt.Sprintf("%d ended %s %v", ctx.Clock(), e.Scene, e.Broken))
	})

	return h
}

// nearest casts the scientist nearest to a tile of room A of the test map.
var nearest = world.SceneCast{Name: "a", By: world.CastNearestOfRole, Role: world.RoleScientist, Tile: maps.Tile{Row: 2, Col: 2}}

// errandScene says two lines, sends its cast on an errand across room A and waits for it, and says
// a third.
func errandScene(name string) world.Scene {
	return world.Scene{
		Name:    name,
		Type:    world.SceneCutscene,
		Trigger: world.SceneTrigger{On: world.OnNewGame},
		Once:    true,
		Cast:    []world.SceneCast{nearest},
		Steps: []world.SceneStep{
			{Do: world.DoSay, Who: "a", Text: "one", Ms: 400, Wait: true},
			{Do: world.DoSay, Who: "a", Text: "two, {a}", Ms: 400, Wait: true},
			{Do: world.DoErrand, Who: "a", Tile: maps.Tile{Row: 4, Col: 4}, Ms: 200, Wait: true},
			{Do: world.DoSay, Who: "a", Text: "three", Ms: 400},
		},
	}
}

func TestASceneOnANewGameSaysItsLinesOnTheClockAndWaitsForItsErrand(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	actor := scene.AddNpc(maps.TileCenter(2, 2))
	scene.World.AddScene(errandScene("opening"))
	h := listen(scene.World)

	scene.Run(10_000)

	require.Len(t, h.lines, 3)
	assert.Equal(t, fmt.Sprintf("%d one", constants.StepMs), h.lines[0])
	assert.Equal(t, fmt.Sprintf("%d two, Scientist", constants.StepMs+400), h.lines[1])

	// The third is said once the errand is over: the walk across the room and the dwell after it
	var at int64
	_, err := fmt.Sscanf(h.lines[2], "%d three", &at)
	require.NoError(t, err)
	assert.Greater(t, at, constants.StepMs+800+200)

	assert.Equal(t, npc.ErrandDone, npc.ErrandOf(scene.World, actor.Entity))
	assert.Less(t, actor.Body().Position.Sub(maps.TileCenter(4, 4)).Len(), float32(constants.TileSize/2))
	assert.Equal(t, []world.SceneEndedEvent{{Scene: "opening"}}, h.ended)
	assert.Empty(t, scene.World.Scenes.Running)
	assert.Equal(t, []int{1}, scene.World.Scenes.Played)
}

func TestASceneWhoseCastIsMissingDoesNotStart(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	scene.AddNpc(maps.TileCenter(2, 2))
	scene.World.AddScene(world.Scene{
		Name:    "zero",
		Type:    world.SceneBeat,
		Trigger: world.SceneTrigger{On: world.OnNewGame},
		Cast:    []world.SceneCast{{Name: "zero", By: world.CastTitle, Title: world.TitlePatientZero}},
		Steps:   []world.SceneStep{{Do: world.DoSay, Who: "zero", Text: "hello", Ms: 400}},
	})
	h := listen(scene.World)

	scene.Run(1_000)

	assert.Empty(t, h.started)
	assert.Empty(t, scene.World.Scenes.Running)
	assert.Empty(t, scene.World.Scenes.Pending)
	assert.Equal(t, []int{0}, scene.World.Scenes.Played)
}

func TestACastMemberThatFallsEndsTheScene(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	actor := scene.AddNpc(maps.TileCenter(2, 2))
	scene.World.AddScene(errandScene("opening"))
	h := listen(scene.World)

	scene.Run(1_000)
	require.Equal(t, []string{"opening"}, h.started)
	require.True(t, npc.ErrandOf(scene.World, actor.Entity).Active())

	world.Damage(scene.World, actor.Entity, 1_000_000)
	scene.Run(100)

	assert.Equal(t, []world.SceneEndedEvent{{Scene: "opening", Broken: true}}, h.ended)
	assert.Len(t, h.lines, 2)
	assert.Empty(t, scene.World.Scenes.Running)
}

func TestASceneThatFollowsAnotherStartsWhenItEnds(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	scene.AddNpc(maps.TileCenter(2, 2))
	scene.World.AddScene(world.Scene{
		Name: "first", Type: world.SceneBeat, Trigger: world.SceneTrigger{On: world.OnNewGame},
		Cast:  []world.SceneCast{nearest},
		Steps: []world.SceneStep{{Do: world.DoSay, Who: "a", Text: "first", Ms: 400, Wait: true}},
	})
	scene.World.AddScene(world.Scene{
		Name: "second", Type: world.ScenePrompt, Trigger: world.SceneTrigger{On: world.OnSceneEnded, Scene: "first"},
		Steps: []world.SceneStep{{Do: world.DoPrompt, Text: "second", Ms: 400, Wait: true}},
	})
	h := listen(scene.World)

	scene.Run(2_000)

	assert.Equal(t, []string{"first", "second"}, h.started)
	assert.Equal(t, []string{fmt.Sprintf("%d first", constants.StepMs), fmt.Sprintf("%d second", constants.StepMs+400+constants.StepMs)}, h.lines)
}

// buildTwin is a world with two npcs and two scenes, the second following the first.
func buildTwin() (*worldtest.Scene, *heard) {
	scene := worldtest.NewTestMapScene()
	scene.AddNpc(maps.TileCenter(2, 2))
	scene.AddNpc(maps.TileCenter(3, 3))
	scene.World.AddScene(errandScene("opening"))
	scene.World.AddScene(world.Scene{
		Name: "after", Type: world.SceneBeat, Trigger: world.SceneTrigger{On: world.OnSceneEnded, Scene: "opening"},
		Cast: []world.SceneCast{nearest, {Name: "b", By: world.CastNearestOfRole, Role: world.RoleScientist, To: "a"}},
		Steps: []world.SceneStep{
			{Do: world.DoFace, Who: "b", At: "a", Ms: 500, Wait: true},
			{Do: world.DoErrand, Who: "b", At: "a", Ms: 300, Wait: true},
			{Do: world.DoSay, Who: "b", Text: "{a}, {b}", Ms: 400, Wait: true},
		},
	})

	return scene, listen(scene.World)
}

func TestTwoWorldsBuiltAlikeAnnounceTheSameScenesAtTheSameMs(t *testing.T) {
	first, firstHeard := buildTwin()
	second, secondHeard := buildTwin()

	first.Run(20_000)
	second.Run(20_000)

	require.Equal(t, []string{"opening", "after"}, firstHeard.started)
	assert.Equal(t, firstHeard.all, secondHeard.all)
}

func TestTheWorldIsCalmWithoutAWatcherAnAlarmOrABurst(t *testing.T) {
	t.Run("a watcher", func(t *testing.T) {
		scene, player := playerScene()
		watcher := scene.AddNpc(maps.TileCenter(2, 8))
		require.True(t, scene.World.Calm())

		watch(scene.World, watcher.Entity, player)
		assert.False(t, scene.World.Calm())

		watch(scene.World, watcher.Entity, watcher.Entity)
		assert.True(t, scene.World.Calm(), "watching another body is calm")
	})

	t.Run("an alarm", func(t *testing.T) {
		scene, player := playerScene()
		require.NoError(t, scene.World.AddAlarm(maps.Tile{Row: 1, Col: 1}))

		require.True(t, world.RaiseAlarm(scene.World, player, maps.Tile{Row: 1, Col: 1}))
		assert.False(t, scene.World.Calm())

		world.ResetAlarms(scene.World)
		assert.True(t, scene.World.Calm())
	})

	t.Run("a burst", func(t *testing.T) {
		scene, _ := playerScene()

		require.True(t, world.Breach(scene.World, 2, 10, maps.EastEdge))
		assert.False(t, scene.World.Calm())
	})
}

// A cutscene whose trigger has come waits while the world is not calm, and starts in the first
// update that finds it calm, which is the update after the one that made it so: the scene system runs
// before what ends a watch, an alarm, or a burst.
func TestACutsceneWaitsForCalm(t *testing.T) {
	for _, test := range []struct {
		name  string
		upset func(*worldtest.Scene, entity.Entity)
	}{
		{"a watcher", func(scene *worldtest.Scene, player entity.Entity) {
			watcher := scene.AddNpc(maps.TileCenter(2, 4))
			watch(scene.World, watcher.Entity, player)
		}},
		{"an alarm", func(scene *worldtest.Scene, player entity.Entity) {
			scene.AddNpc(maps.TileCenter(2, 8))
			require.NoError(t, scene.World.AddAlarm(maps.Tile{Row: 1, Col: 1}))
			require.True(t, world.RaiseAlarm(scene.World, player, maps.Tile{Row: 1, Col: 1}))
		}},
		{"a burst", func(scene *worldtest.Scene, _ entity.Entity) {
			require.True(t, world.Breach(scene.World, 2, 10, maps.EastEdge))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			scene, player := playerScene()
			scene.World.AddScene(world.Scene{
				Name: "cut", Type: world.SceneCutscene, Trigger: world.SceneTrigger{On: world.OnNewGame},
				Cast:  []world.SceneCast{{Name: "me", By: world.CastPlayer}},
				Steps: []world.SceneStep{{Do: world.DoSay, Who: "me", Text: "calm", Ms: 400}},
			})
			test.upset(scene, player)
			require.False(t, scene.World.Calm())

			started, calmBefore, updates := false, false, 0
			scene.World.SceneStarted.Subscribe(func(world.SceneStartedEvent) {
				started = true
				assert.True(t, calmBefore, "started in an update that did not find the world calm")
			})

			for !started {
				require.Less(t, updates, 120_000/int(constants.StepMs), "never calm")
				calmBefore = scene.World.Calm()
				scene.Systems.Process(constants.StepMs)
				updates++

				if !started {
					require.Equal(t, []world.PendingScene{{Scene: 0}}, scene.World.Scenes.Pending)
				}
			}

			assert.Greater(t, updates, 1, "the world was calm at once")
		})
	}
}

// playerScene is the test map with the player's body in room A.
func playerScene() (*worldtest.Scene, entity.Entity) {
	scene := worldtest.NewTestMapScene()
	return scene, world.CreatePlayer(scene.World, maps.TileCenter(3, 2))
}

// watch has an npc watch a body, as the suspicion system has one at the top of its level.
func watch(ctx *world.World, watcher, subject entity.Entity) {
	component, _ := ctx.SuspicionComponentManager.GetComponent(watcher)
	component.Level, component.Watching, component.Subject = world.SuspicionMax*1000, true, subject
}

// roomScene is a scene of a type started by the player's body entering room B of the test map, that
// says a line over the body that entered.
func roomScene(kind world.SceneType, once bool, cooldownMs int64) world.Scene {
	return world.Scene{
		Name: "room", Type: kind, Once: once, CooldownMs: cooldownMs,
		Trigger: world.SceneTrigger{On: world.OnRoomEntered, Tile: maps.Tile{Row: 3, Col: 8}},
		Cast: []world.SceneCast{
			{Name: "who", By: world.CastTriggerBody},
			{Name: "where", By: world.CastTriggerTile},
		},
		Steps: []world.SceneStep{
			{Do: world.DoFace, Who: "who", At: "where", Ms: 16, Wait: true},
			{Do: world.DoSay, Who: "who", Text: "in", Ms: 400, Wait: true},
		},
	}
}

// put moves a body to the middle of a tile, as if it had walked there.
func put(ctx *world.World, body entity.Entity, row, col int) {
	component, _ := ctx.PhysicsComponentManager.GetComponent(body)
	component.Body.Position = maps.TileCenter(row, col)
}

// inA and inB are tiles of rooms A and B of the test map.
var (
	inA = maps.Tile{Row: 3, Col: 2}
	inB = maps.Tile{Row: 3, Col: 8}
)

func TestEnteringARoomStartsItsSceneOnce(t *testing.T) {
	scene, player := playerScene()
	scene.World.AddScene(roomScene(world.SceneBeat, false, 0))
	h := listen(scene.World)

	scene.Run(200)
	require.Empty(t, h.started, "the body was in room A")

	put(scene.World, player, inB.Row, inB.Col)
	scene.Run(2_000)

	assert.Equal(t, []string{"room"}, h.started, "staying in the room is one entry")
	assert.Equal(t, []world.SceneEndedEvent{{Scene: "room"}}, h.ended)
	require.Len(t, scene.World.Scenes.Lines, 0)
	assert.Equal(t, []int{1}, scene.World.Scenes.Played)
}

func TestABodyThatStartsInTheRoomHasNotEnteredIt(t *testing.T) {
	scene, _ := playerScene()
	put(scene.World, mustPlayer(t, scene), inB.Row, inB.Col)
	scene.World.AddScene(roomScene(world.SceneBeat, false, 0))
	h := listen(scene.World)

	scene.Run(1_000)

	assert.Empty(t, h.started)
}

func TestAOnceScenePlaysOnceForTwoEntries(t *testing.T) {
	scene, player := playerScene()
	scene.World.AddScene(roomScene(world.SceneBeat, true, 0))
	h := listen(scene.World)

	for range 2 {
		scene.Run(100)
		put(scene.World, player, inB.Row, inB.Col)
		scene.Run(1_000)
		put(scene.World, player, inA.Row, inA.Col)
	}
	scene.Run(100)

	assert.Equal(t, []string{"room"}, h.started)
	assert.Empty(t, scene.World.Scenes.Rooms, "a Once scene that has played is no longer watched")
}

func TestASceneThatIsNotOncePlaysAgainAfterItsCooldown(t *testing.T) {
	scene, player := playerScene()
	scene.World.AddScene(roomScene(world.SceneBeat, false, 3_000))
	h := listen(scene.World)

	enter := func() {
		put(scene.World, player, inA.Row, inA.Col)
		scene.Run(100)
		put(scene.World, player, inB.Row, inB.Col)
		scene.Run(1_000)
	}

	scene.Run(100)
	enter()
	enter()
	assert.Equal(t, []string{"room"}, h.started, "an entry within the cooldown is let go")

	scene.Run(3_000)
	enter()
	assert.Equal(t, []string{"room", "room"}, h.started)
}

func TestAnEntryWhileTheSceneRunsIsLetGo(t *testing.T) {
	scene, player := playerScene()
	long := roomScene(world.SceneBeat, false, 0)
	long.Steps = append(long.Steps, world.SceneStep{Do: world.DoWait, Ms: 5_000})
	scene.World.AddScene(long)
	h := listen(scene.World)

	scene.Run(100)
	put(scene.World, player, inB.Row, inB.Col)
	scene.Run(500)
	require.Len(t, scene.World.Scenes.Running, 1)

	put(scene.World, player, inA.Row, inA.Col)
	scene.Run(100)
	put(scene.World, player, inB.Row, inB.Col)
	scene.Run(10_000)

	assert.Equal(t, []string{"room"}, h.started)
	assert.Empty(t, scene.World.Scenes.Pending)
}

// raise raises an alarm in room C of the test map, so that the world is not calm until it is
// answered.
func raise(t *testing.T, scene *worldtest.Scene, by entity.Entity) {
	t.Helper()
	scene.AddNpc(maps.TileCenter(10, 5))
	require.NoError(t, scene.World.AddAlarm(maps.Tile{Row: 12, Col: 5}))
	require.True(t, world.RaiseAlarm(scene.World, by, maps.Tile{Row: 12, Col: 5}))
	require.False(t, scene.World.Calm())
}

func TestACutsceneEnteredAndLeftBeforeCalmIsDropped(t *testing.T) {
	scene, player := playerScene()
	scene.World.AddScene(roomScene(world.SceneCutscene, false, 0))
	h := listen(scene.World)
	raise(t, scene, player)

	scene.Run(100)
	put(scene.World, player, inB.Row, inB.Col)
	scene.Run(constants.StepMs)
	require.Equal(t, []world.PendingScene{{
		Scene:     0,
		Triggered: world.SceneTriggered{Body: player, HasBody: true, Tile: inB, HasTile: true},
	}}, scene.World.Scenes.Pending)

	put(scene.World, player, inA.Row, inA.Col)
	scene.Run(constants.StepMs)
	assert.Empty(t, scene.World.Scenes.Pending, "the body left before the world was calm")

	scene.Run(60_000)
	require.True(t, scene.World.Calm())
	assert.Empty(t, h.started)
}

// A breach between the entry and the start of a cutscene that waits for calm joins rooms A and B;
// the body that walked back into A is still in the room of the tile, as the rooms are now, and the
// scene starts when the world is calm.
func TestTheRoomOfACutsceneWaitingForCalmFollowsABreach(t *testing.T) {
	scene, player := playerScene()
	scene.World.AddScene(roomScene(world.SceneCutscene, false, 0))
	h := listen(scene.World)
	raise(t, scene, player)

	scene.Run(100)
	put(scene.World, player, inB.Row, inB.Col)
	scene.Run(constants.StepMs)
	require.Len(t, scene.World.Scenes.Pending, 1)

	require.True(t, world.Breach(scene.World, 1, 5, maps.EastEdge))
	put(scene.World, player, inA.Row, inA.Col)
	scene.Run(60_000)

	assert.Equal(t, []string{"room"}, h.started)
}

func TestAWorldWithNoSceneArmedWatchesNoRoom(t *testing.T) {
	scene, _ := playerScene()
	scene.World.AddScene(errandScene("opening"))
	assert.Empty(t, scene.World.Scenes.Rooms)

	scene.World.AddScene(roomScene(world.SceneBeat, true, 0))
	assert.Equal(t, []world.RoomWatch{{Scene: 1}}, scene.World.Scenes.Rooms)
}

func mustPlayer(t *testing.T, scene *worldtest.Scene) entity.Entity {
	t.Helper()
	player, ok := scene.World.Controlled()
	require.True(t, ok)
	return player
}
