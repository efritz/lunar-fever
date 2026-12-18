package npc_test

import (
	"fmt"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The alarm of these tests is on the tile in the top left corner of room B of the test map, against
// the wall it shares with room A. A tile from it through that wall is in room A, and its walk to the
// alarm goes round by the door between the rooms.
var (
	answerAlarm  = maps.Tile{Row: 1, Col: 6}
	throughWall  = maps.TileCenter(1, 5)
	inRoomB      = maps.TileCenter(3, 7)
	farInRoomC   = maps.TileCenter(12, 10)
	secondAlarm  = maps.Tile{Row: 12, Col: 3}
	nearSecondAt = maps.TileCenter(11, 4)
)

// answerScene is the test map with every system running and the alarm of these tests on it, and a
// raiser at the far end of room C, out of the way of the answer.
func answerScene(t *testing.T, opts ...world.Option) (*worldtest.Scene, *worldtest.Actor) {
	t.Helper()

	scene := worldtest.NewScene(maps.NewTestMap(), opts...)
	require.NoError(t, scene.World.AddAlarm(answerAlarm))

	return scene, scene.AddNpc(farInRoomC)
}

func answering(scene *worldtest.Scene, actor *worldtest.Actor) (world.AnswerComponent, bool) {
	return world.Answering(scene.World, actor.Entity)
}

func TestTheNpcNearerByWalkAnswersAndNotTheNearerInALine(t *testing.T) {
	scene, raiser := answerScene(t)
	behindWall := scene.AddNpc(throughWall)
	open := scene.AddNpc(inRoomB)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))

	answer, ok := answering(scene, open)
	require.True(t, ok, "the one in room B is the shorter walk")
	assert.Equal(t, answerAlarm, answer.Tile)
	assert.Equal(t, world.AnswerWalking, answer.Phase)
	require.NotNil(t, open.Path.Target)
	assert.Equal(t, maps.TileCenter(answerAlarm.Row, answerAlarm.Col), *open.Path.Target)

	_, ok = answering(scene, behindWall)
	assert.False(t, ok, "the one through the wall is nearer in a line, and further to walk")
	_, ok = answering(scene, raiser)
	assert.False(t, ok, "the raiser does not answer its own alarm")
}

func TestTheRaiserAnInfectedNpcAWatcherAndARobotNeverAnswer(t *testing.T) {
	scene, far := answerScene(t)
	raiser := scene.AddNpc(maps.TileCenter(2, 6))
	infected := scene.AddNpc(inRoomB)
	watcher := scene.AddNpc(maps.TileCenter(3, 8))
	robot := scene.AddRobot(maps.TileCenter(2, 7))

	require.True(t, world.Infect(scene.World, infected.Entity))
	suspicion, ok := scene.World.SuspicionComponentManager.GetComponent(watcher.Entity)
	require.True(t, ok)
	suspicion.Level, suspicion.Watching = world.SuspicionMax*1000, true

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))

	for name, actor := range map[string]*worldtest.Actor{"raiser": raiser, "infected": infected, "watcher": watcher, "robot": robot} {
		_, ok := answering(scene, actor)
		assert.False(t, ok, "the %s does not answer", name)
	}

	// The npc at the far end of room C is nearly fourteen tiles away to walk, within reach
	_, ok = answering(scene, far)
	assert.True(t, ok, "and the only one that may answer does")
}

func TestAnNpcBeyondReachDoesNotAnswer(t *testing.T) {
	tuning := world.DefaultTuning()
	tuning.Answer.Reach = 3 * 64
	scene, raiser := answerScene(t, world.WithTuning(tuning))
	far := scene.AddNpc(maps.TileCenter(5, 10))

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))

	_, ok := answering(scene, far)
	assert.False(t, ok, "five tiles from the alarm, beyond a reach of three")
	scene.Run(5000)
	assert.Nil(t, far.Path.Target)
}

func TestASecondAlarmRaisedWhileTheFirstIsAnsweredSendsASecondNpc(t *testing.T) {
	scene, raiser := answerScene(t)
	require.NoError(t, scene.World.AddAlarm(secondAlarm))
	first := scene.AddNpc(inRoomB)
	second := scene.AddNpc(nearSecondAt)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	answer, ok := answering(scene, first)
	require.True(t, ok)
	require.Equal(t, answerAlarm, answer.Tile)

	scene.Run(200)
	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, secondAlarm))

	answer, ok = answering(scene, second)
	require.True(t, ok, "the first answers already, and the next nearest is sent")
	assert.Equal(t, secondAlarm, answer.Tile)
	answer, ok = answering(scene, first)
	require.True(t, ok)
	assert.Equal(t, answerAlarm, answer.Tile, "the first keeps its answer")
}

func TestTheConsolesSendDropsTheAnswer(t *testing.T) {
	scene, raiser := answerScene(t)
	answerer := scene.AddNpc(inRoomB)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	scene.Run(200)
	_, ok := answering(scene, answerer)
	require.True(t, ok)

	npc.SendTo(scene.World, maps.TileCenter(10, 8))
	scene.Run(16)

	_, ok = answering(scene, answerer)
	assert.False(t, ok, "sent elsewhere, it answers no longer")
	require.NotNil(t, answerer.Path.Target)
	assert.Equal(t, maps.TileCenter(10, 8), *answerer.Path.Target, "and goes where it was sent")
}

func TestAnAnswererThatArrivesBeginsToLook(t *testing.T) {
	scene, raiser := answerScene(t)
	answerer := scene.AddNpc(maps.TileCenter(5, 9))

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))

	arrivedMs := int64(-1)
	elapsed := int64(0)
	scene.Run(10000, func() {
		elapsed += 8
		if answer, ok := answering(scene, answerer); ok && answer.Phase == world.AnswerLooking && arrivedMs < 0 {
			arrivedMs = elapsed
		}
	})

	require.Positive(t, arrivedMs, "it arrives")
	assert.Less(t, arrivedMs, int64(5000), "from four tiles off, in a few seconds")
	middle := maps.TileCenter(answerAlarm.Row, answerAlarm.Col)
	assert.LessOrEqual(t, answerer.Body().Position.Sub(middle).Len(), scene.World.Tuning.Answer.ArriveReach)
}

// The answer is chosen once, when the alarm is raised, and the walk and the arrival are of the
// world's update, which reaches the same at any length of step to within the steps themselves.
func TestTheSameAnswererArrivesAtAnyLengthOfStep(t *testing.T) {
	arrivals := map[int64]int64{}

	for _, stepMs := range []int64{1, 16, 33} {
		t.Run(fmt.Sprintf("updates of %dms", stepMs), func(t *testing.T) {
			scene, raiser := answerScene(t)
			scene.AddNpc(throughWall)
			answerer := scene.AddNpc(maps.TileCenter(4, 8))

			require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
			_, ok := answering(scene, answerer)
			require.True(t, ok)

			for elapsedMs := int64(0); elapsedMs < 10000; elapsedMs += stepMs {
				scene.Systems.Process(stepMs)
				if answer, ok := answering(scene, answerer); ok && answer.Phase == world.AnswerLooking {
					arrivals[stepMs] = elapsedMs
					break
				}
			}

			require.Contains(t, arrivals, stepMs, "it arrives")
		})
	}

	for _, stepMs := range []int64{16, 33} {
		assert.InDelta(t, arrivals[1], arrivals[stepMs], 100, "arrived at %dms with steps of 1ms, at %dms with steps of %dms", arrivals[1], arrivals[stepMs], stepMs)
	}
}

// With a player in the base, an answerer is wary all the way to the alarm, for the alarm, and does not
// turn round to raise another.
func TestAnAnswererIsWaryOnItsWayAndRaisesNoOtherAlarm(t *testing.T) {
	scene, raiser := answerScene(t)
	require.NoError(t, scene.World.AddAlarm(secondAlarm))
	world.CreatePlayer(scene.World, maps.TileCenter(10, 9))
	answerer := scene.AddNpc(maps.TileCenter(5, 9))

	var reacted []world.NpcReactedEvent
	scene.World.NpcReacted.Subscribe(func(e world.NpcReactedEvent) { reacted = append(reacted, e) })

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	scene.Run(2000)

	_, ok := answering(scene, answerer)
	require.True(t, ok)
	assert.Equal(t, scene.World.Tuning.Suspicion.AnswerAt, world.Suspicion(scene.World, answerer.Entity))
	assert.Empty(t, reacted)
}

// runUntilLooking updates a scene until an answerer has begun to look, and returns how long that took.
func runUntilLooking(t *testing.T, scene *worldtest.Scene, answerer *worldtest.Actor) int64 {
	t.Helper()

	for elapsedMs := int64(0); elapsedMs < 20_000; elapsedMs += constants.StepMs {
		scene.Systems.Process(constants.StepMs)
		if answer, ok := answering(scene, answerer); ok && answer.Phase == world.AnswerLooking {
			return elapsedMs + constants.StepMs
		}
	}

	require.Fail(t, "the answerer never began to look")
	return 0
}

func answeredEvents(scene *worldtest.Scene) *[]world.AlarmAnsweredEvent {
	var answered []world.AlarmAnsweredEvent
	scene.World.AlarmAnswered.Subscribe(func(e world.AlarmAnsweredEvent) { answered = append(answered, e) })
	return &answered
}

func raised(scene *worldtest.Scene, tile maps.Tile) bool {
	alarm, ok := scene.World.AlarmOn(tile)
	return ok && alarm.Raised
}

func TestAnAnswererThatSeesNothingClearsTheAlarmAtTheEndOfItsLook(t *testing.T) {
	scene, raiser := answerScene(t)
	world.CreatePlayer(scene.World, maps.TileCenter(12, 8))
	answerer := scene.AddNpc(maps.TileCenter(5, 9))
	answered := answeredEvents(scene)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	runUntilLooking(t, scene, answerer)
	facingAtArrival := answerer.Body().Orient

	lookMs := scene.World.Tuning.Answer.LookMs
	scene.Run(lookMs - 2*constants.StepMs)
	assert.True(t, raised(scene, answerAlarm), "still looking")
	assert.Empty(t, *answered)
	assert.NotEqual(t, facingAtArrival, answerer.Body().Orient, "it turns in place as it looks")
	assert.Less(t, answerer.Body().LinearVelocity.Len(), float32(world.StandingSpeed), "and stands")

	scene.Run(2 * constants.StepMs)
	assert.False(t, raised(scene, answerAlarm), "it saw nothing, and put the alarm back")
	require.Len(t, *answered, 1)
	assert.Equal(t, world.AlarmAnsweredEvent{By: answerer.Entity, Tile: answerAlarm, Cleared: true}, (*answered)[0])
	_, ok := answering(scene, answerer)
	assert.False(t, ok)
}

// The player runs back and forth in room B once the answerer has begun to look, behind it as often as
// in front of it: it sees all round, watches before its look ends, and the alarm keeps ringing.
func TestAnAnswererThatSeesARunDuringItsLookWatchesAndLeavesTheAlarmRaised(t *testing.T) {
	scene, raiser := answerScene(t)
	player := world.CreatePlayer(scene.World, maps.TileCenter(4, 10))
	playerBody, ok := scene.World.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	answerer := scene.AddNpc(maps.TileCenter(5, 9))
	answered := answeredEvents(scene)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	runUntilLooking(t, scene, answerer)

	watchedMs := int64(-1)
	speed := float32(0.4)
	for elapsedMs := int64(0); elapsedMs < scene.World.Tuning.Answer.LookMs; elapsedMs += constants.StepMs {
		if x := playerBody.Body.Position.X; x > maps.TileCenter(4, 10).X {
			speed = -0.4
		} else if x < maps.TileCenter(4, 7).X {
			speed = 0.4
		}
		playerBody.Body.LinearVelocity = worldtest.V(speed, 0)

		scene.Systems.Process(constants.StepMs)
		if _, watching := world.Watching(scene.World, answerer.Entity); watching && watchedMs < 0 {
			watchedMs = elapsedMs
		}
	}

	require.Positive(t, watchedMs, "it watches during its look")
	assert.True(t, raised(scene, answerAlarm), "and the alarm keeps ringing")
	require.Len(t, *answered, 1)
	assert.Equal(t, world.AlarmAnsweredEvent{By: answerer.Entity, Tile: answerAlarm, Cleared: false}, (*answered)[0])
}

func TestAnAlarmResetByTheConsoleDropsTheAnswer(t *testing.T) {
	scene, raiser := answerScene(t)
	answerer := scene.AddNpc(maps.TileCenter(5, 9))
	answered := answeredEvents(scene)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, answerAlarm))
	runUntilLooking(t, scene, answerer)

	require.Equal(t, 1, world.ResetAlarms(scene.World))
	scene.Run(constants.StepMs)

	_, ok := answering(scene, answerer)
	assert.False(t, ok)
	require.Len(t, *answered, 1)
	assert.False(t, (*answered)[0].Cleared)
}
