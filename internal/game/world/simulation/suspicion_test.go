package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func suspicionScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range SuspicionScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no suspicion scenario is named "+name)
	return Scenario{}
}

func recordOf(t *testing.T, result Result, actor string) SuspicionRecord {
	t.Helper()

	for _, record := range result.Suspicions {
		if record.Actor == actor {
			return record
		}
	}

	require.FailNow(t, "no record of "+actor)
	return SuspicionRecord{}
}

func TestABodyThatWalksPastAnNpcRaisesNothingInTheSimulator(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-walks"))

	record := recordOf(t, result, "npc")
	assert.Zero(t, record.PeakPoints)
	assert.Equal(t, int64(-1), record.WatchAtMs)
}

func TestABodyThatRunsPastAnNpcMakesItWatchAfterEnoughRunning(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-runs"))
	tuning := world.DefaultTuning().Suspicion

	record := recordOf(t, result, "npc")
	assert.GreaterOrEqual(t, record.PeakPoints, tuning.WatchAt)

	// Never sooner than the time of running that it takes, which is only some of the time the
	// body is going back and forth (it slows to turn)
	assert.GreaterOrEqual(t, record.WatchAtMs, tuning.WatchAt*1000/tuning.RunningPerSecond)
}

func TestABodyThatCarriesAChargePastAnNpcIsWatchedAtTheRateOfTheCharge(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-charge"))
	tuning := world.DefaultTuning().Suspicion

	record := recordOf(t, result, "npc")
	assert.InDelta(t, tuning.WatchAt*1000/tuning.ChargePerSecond, record.WatchAtMs, 50)
}

func TestARunBehindAWallStubIsNotSeen(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-hidden"))

	assert.Zero(t, recordOf(t, result, "npc").PeakPoints)
}

func TestOfTwoNpcsOnlyTheOneThatLooksAtTheRunnerWatchesAndTheOtherIsMadeWaryByIt(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-looks-away"))
	tuning := world.DefaultTuning().Suspicion

	assert.Positive(t, recordOf(t, result, "npc").PeakPoints)
	assert.GreaterOrEqual(t, recordOf(t, result, "npc").WatchAtMs, int64(0))

	// It sees nothing of the run while it is calm, and sees its neighbor watch: wary, by spread. Wary,
	// it looks around, and catches the run from the end of the row, where the runner is 124 degrees
	// from the way it faces: a little above the cap, and never to the watch
	away := recordOf(t, result, "away")
	assert.Greater(t, away.PeakPoints, tuning.SpreadCap)
	assert.Less(t, away.PeakPoints, tuning.WatchAt)
	assert.Equal(t, int64(-1), away.WatchAtMs)
}

func TestSuspicionScenariosAreTheSameOnEveryRunAndLeaveTheSimulationAsItWas(t *testing.T) {
	sim := OnMap(maps.NewTestMap())
	first := sim.Run(suspicionScenario(t, "suspicion-runs"))
	second := sim.Run(suspicionScenario(t, "suspicion-runs"))

	assert.Equal(t, first.Suspicions, second.Suspicions)
	_, ok := sim.ctx.Controlled()
	assert.False(t, ok, "the carrier is gone with the run")
	assert.Zero(t, world.Suspicion(sim.ctx, sim.npc.entity), "and the npc of the simulation suspects nothing")
}

func TestARunWithNoPlayerHasNoRecordsOfSuspicion(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(FixedScenarios()[0])

	assert.Empty(t, result.Suspicions)
}

func TestAnNpcThatSeesAnInfectionWatchesBeforeItIsDone(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-infects"))
	tuning := world.DefaultTuning()

	require.Len(t, result.Infections, 1)
	assert.Equal(t, "npc", result.Infections[0].Actor)

	witness := recordOf(t, result, "witness")
	assert.Positive(t, witness.WatchAtMs)
	assert.InDelta(t, tuning.Suspicion.WatchAt*1000/tuning.Suspicion.InfectingPerSecond, witness.WatchAtMs, 50)
	assert.Less(t, witness.WatchAtMs, result.Infections[0].TimeMs, "before the infection completes")

	// The one infected is not alarmed by the act. It is made a little wary by the witness that it
	// sees watching, in the last second before it is infected, and no more
	infected := recordOf(t, result, "npc")
	assert.Less(t, infected.PeakPoints, tuning.Suspicion.SpreadCap)
	assert.Equal(t, int64(-1), infected.WatchAtMs)
}

func TestAnInfectionBehindAWallIsNotWitnessed(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-infects-hidden"))

	require.Len(t, result.Infections, 1)
	assert.Zero(t, recordOf(t, result, "witness").PeakPoints)
}

func TestAHandlerOutOfThePlaceOfItsRoleIsWatchedAtTheRateOfIt(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-out-of-place"))
	tuning := world.DefaultTuning().Suspicion

	record := recordOf(t, result, "npc")
	assert.InDelta(t, tuning.WatchAt*1000/tuning.OutOfPlacePerSecond, record.WatchAtMs, 50)
}

func TestAHandlerWhereItsRoleGoesRaisesNothing(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-in-place"))

	record := recordOf(t, result, "npc")
	assert.Zero(t, record.PeakPoints)
	assert.Equal(t, int64(-1), record.WatchAtMs)
}

func TestAnNpcThatSeesARunRaisesTheNearestAlarm(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-alarm"))

	require.Len(t, result.Alarms, 1)
	assert.Equal(t, "npc", result.Alarms[0].Actor)
	assert.Equal(t, maps.Tile{Row: 1, Col: 8}, result.Alarms[0].Tile, "the one in room B, a shorter walk than room C's")
}

func TestACarrierBesideACalmNpcInfectsIt(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-beside-calm"))

	require.Len(t, result.Infections, 1)
	assert.Equal(t, "npc", result.Infections[0].Actor)
	assert.Equal(t, world.DefaultTuning().Body.InfectionMs, result.Infections[0].TimeMs)
}

func TestACarrierBesideAWatcherDoesNotInfectItSinceItBacksOutOfReach(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-beside-watcher"))

	assert.Empty(t, result.Infections)
	assert.Equal(t, constants.StepMs, recordOf(t, result, "npc").WatchAtMs, "it watches from the first update")

	track := result.Tracks[0]
	end := track.Frames[len(track.Frames)-1].Position
	assert.Greater(t, end.Sub(maps.TileCenter(4, 2)).Len(), world.InfectionReach, "it ends out of reach of the carrier")
}

func TestACarrierBesideACorneredWatcherInfectsIt(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(suspicionScenario(t, "suspicion-beside-cornered"))

	require.Len(t, result.Infections, 1)
	assert.Equal(t, "npc", result.Infections[0].Actor)
	assert.Equal(t, world.DefaultTuning().Body.InfectionMs, result.Infections[0].TimeMs, "in no more time than a calm npc takes")
}
