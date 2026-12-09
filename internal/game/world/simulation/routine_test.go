package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func routineResult(t *testing.T, name string) Result {
	t.Helper()

	for _, scenario := range RoutineScenarios() {
		if scenario.Name == name {
			return OnMap(maps.NewTestMap()).Run(scenario)
		}
	}

	require.FailNow(t, "no routine scenario is named "+name)
	return Result{}
}

func stopsOf(t *testing.T, result Result, actor string) []string {
	t.Helper()

	for _, record := range result.Routines {
		if record.Actor == actor {
			var stops []string
			for _, step := range record.Steps {
				stops = append(stops, step.Stop)
			}

			return stops
		}
	}

	require.FailNow(t, "no routine of "+actor)
	return nil
}

func TestAHandlerGoesRoundItsLoopInOrder(t *testing.T) {
	result := routineResult(t, "routine-loop")
	assert.Empty(t, result.Problems)

	stops := stopsOf(t, result, "handler")
	require.GreaterOrEqual(t, len(stops), 8, "about five seconds a step, over a minute")

	for i, stop := range stops {
		assert.Equal(t, []string{"stores", "the bay"}[i%2], stop, "step %d", i)
	}
}

func TestTwoHandlersBegunAtDifferentStepsAreAtDifferentStops(t *testing.T) {
	result := routineResult(t, "routine-offset")

	first, second := stopsOf(t, result, "first"), stopsOf(t, result, "second")
	assert.Equal(t, "stores", first[0])
	assert.Equal(t, "the bay", second[0])
}

func TestAStopThatNoWalkReachesIsGivenUpAndTheLoopGoesOn(t *testing.T) {
	result := routineResult(t, "routine-unreachable")

	stops := stopsOf(t, result, "handler")
	require.GreaterOrEqual(t, len(stops), 6)
	assert.Equal(t, []string{"stores", "the closet", "the bay", "stores", "the closet", "the bay"}, stops[:6])

	var closetMs, bayMs int64
	for _, step := range result.Routines[0].Steps[:3] {
		switch step.Stop {
		case "the closet":
			closetMs = step.BeganMs
		case "the bay":
			bayMs = step.BeganMs
		}
	}

	assert.GreaterOrEqual(t, bayMs-closetMs, int64(6000), "not given up before the time the scenario sets")
}

func TestARoutineScenarioRunTwiceGivesTheSameSteps(t *testing.T) {
	for _, scenario := range RoutineScenarios() {
		a := OnMap(maps.NewTestMap()).Run(scenario)
		b := OnMap(maps.NewTestMap()).Run(scenario)
		assert.Equal(t, a.Routines, b.Routines, scenario.Name)
	}
}
