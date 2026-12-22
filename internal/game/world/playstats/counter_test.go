package playstats_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/playstats"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The alarm of these tests is in the top left corner of room B of the test map. The raiser stands
// at the far end of room C, out of the way, and the answerer in room B; the player is in room C,
// where the answerer looking round from the alarm does not see them.
var (
	alarmTile  = maps.Tile{Row: 1, Col: 6}
	raiserAt   = maps.TileCenter(12, 10)
	answererAt = maps.TileCenter(5, 9)
	playerAt   = maps.TileCenter(12, 8)
)

// alarmScene is the test map with every system running, the alarm, an infected player, a raiser,
// and an answerer, and a counter made with it.
func alarmScene(t *testing.T) (*worldtest.Scene, *worldtest.Actor, *playstats.Counter) {
	t.Helper()

	scene := worldtest.NewTestMapScene()
	require.NoError(t, scene.World.AddAlarm(alarmTile))
	player := world.CreatePlayer(scene.World, playerAt)
	require.True(t, world.Infect(scene.World, player))
	raiser := scene.AddNpc(raiserAt)
	scene.AddNpc(answererAt)

	return scene, raiser, playstats.NewCounter(scene.World)
}

func raised(scene *worldtest.Scene) bool {
	alarm, ok := scene.World.AlarmOn(alarmTile)
	return ok && alarm.Raised
}

func TestATakeWithNothingHappeningIsTheStateAndNoCounts(t *testing.T) {
	scene, _, counter := alarmScene(t)
	scene.Run(1000)

	assert.Equal(t, playstats.Sample{
		ClockMs:    scene.World.Clock(),
		Outcome:    "playing",
		Infected:   1,
		Uninfected: 2,
		Npcs:       2,
	}, counter.Take())
}

func TestAnAlarmRaisedAnsweredAndClearedIsCountedInTheSamplesItHappenedBefore(t *testing.T) {
	scene, raiser, counter := alarmScene(t)

	require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, alarmTile))
	first := counter.Take()
	assert.Equal(t, 1, first.AlarmsRaised)
	assert.Equal(t, 1, first.AlarmsRaisedNow, "it rings at the sample")
	assert.Zero(t, first.AlarmsAnswered)

	for elapsedMs := int64(0); raised(scene); elapsedMs += constants.StepMs {
		require.Less(t, elapsedMs, int64(60_000), "the answerer never cleared the alarm")
		scene.Systems.Process(constants.StepMs)
	}

	second := counter.Take()
	assert.Zero(t, second.AlarmsRaised, "it was counted in the sample before")
	assert.Zero(t, second.AlarmsRaisedNow)
	assert.Equal(t, 1, second.AlarmsAnswered)
	assert.Equal(t, 1, second.AlarmsCleared, "the answerer saw nothing and called it off")

	third := counter.Take()
	assert.Zero(t, third.AlarmsAnswered)
	assert.Zero(t, third.AlarmsCleared)
}

func TestAnInfectionStartedAndCompletedBetweenTwoTakesCountsOnceInTheSecond(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	player := world.CreatePlayer(scene.World, maps.TileCenter(4, 2))
	require.True(t, world.Infect(scene.World, player))
	target := scene.AddNpc(maps.TileCenter(4, 3))
	counter := playstats.NewCounter(scene.World)
	scene.Run(constants.StepMs)

	before := counter.Take()
	assert.Zero(t, before.InfectionsStarted)
	assert.Equal(t, 1, before.Uninfected)

	require.True(t, world.StartInfection(scene.World, player, target.Entity))
	scene.Run(scene.World.Tuning.Body.InfectionMs + 10*constants.StepMs)
	require.True(t, scene.World.Infected(target.Entity))

	after := counter.Take()
	assert.Equal(t, 1, after.InfectionsStarted)
	assert.Equal(t, 1, after.InfectionsCompleted)
	assert.Equal(t, 2, after.Infected)
	assert.Zero(t, after.Uninfected)
	assert.Equal(t, "won", after.Outcome, "nobody is left to infect")

	next := counter.Take()
	assert.Zero(t, next.InfectionsStarted)
	assert.Zero(t, next.InfectionsCompleted)
}

func TestTheCountsOfEachTopicAreKeptUntilTheNextTake(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	counter := playstats.NewCounter(scene.World)

	scene.World.NpcWary.Publish(world.NpcWaryEvent{})
	scene.World.NpcAlerted.Publish(world.NpcAlertedEvent{})
	scene.World.EntityPossessed.Publish(world.EntityPossessedEvent{})
	scene.World.EntityDied.Publish(world.EntityDeathEvent{})
	scene.World.EntityDied.Publish(world.EntityDeathEvent{})
	scene.World.WallBreached.Publish(world.WallBreachedEvent{})
	scene.World.AlarmAnswered.Publish(world.AlarmAnsweredEvent{Cleared: false})

	sample := counter.Take()
	assert.Equal(t, 1, sample.NpcsWary)
	assert.Equal(t, 1, sample.NpcsAlerted)
	assert.Equal(t, 1, sample.Switches)
	assert.Equal(t, 2, sample.Deaths)
	assert.Equal(t, 1, sample.Breaches)
	assert.Equal(t, 1, sample.AlarmsAnswered)
	assert.Zero(t, sample.AlarmsCleared, "an answer that saw something leaves the alarm ringing")

	assert.Equal(t, playstats.Sample{Outcome: "won"}, counter.Take(), "an empty world has nobody to infect")
}

func TestTheSuspicionOfTheNpcsIsCountedMaxAndMean(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	calm := scene.AddNpc(maps.TileCenter(2, 2))
	wary := scene.AddNpc(maps.TileCenter(12, 10))
	counter := playstats.NewCounter(scene.World)

	require.True(t, world.SetSuspicion(scene.World, calm.Entity, 3))
	require.True(t, world.SetSuspicion(scene.World, wary.Entity, 40))
	component, ok := scene.World.SuspicionComponentManager.GetComponent(wary.Entity)
	require.True(t, ok)
	component.Wary, component.Watching = true, true

	sample := counter.Take()
	assert.Equal(t, 2, sample.Npcs)
	assert.Equal(t, 1, sample.Wary)
	assert.Equal(t, 1, sample.Watching)
	assert.Equal(t, int64(40), sample.SuspicionMax)
	assert.Equal(t, int64(21), sample.SuspicionMean, "43 points over two npcs, rounded down")
}

func TestTwoWorldsBuiltAlikeGiveTheSameSamples(t *testing.T) {
	samples := func() []playstats.Sample {
		scene, raiser, counter := alarmScene(t)
		require.True(t, world.RaiseAlarm(scene.World, raiser.Entity, alarmTile))

		var samples []playstats.Sample
		for range 30 {
			scene.Run(1000)
			samples = append(samples, counter.Take())
		}

		return samples
	}

	first := samples()
	assert.Equal(t, first, samples())

	answered := 0
	for _, sample := range first {
		answered += sample.AlarmsAnswered
	}
	assert.Equal(t, 1, answered, "the run saw the alarm answered")
}
