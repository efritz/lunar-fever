package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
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

func deliveryScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range DeliveryScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no delivery scenario is named "+name)
	return Scenario{}
}

// The case is in the locker at the start, in the handler's inventory while it is at the bay, and
// back in the locker when the loop has gone round.
func TestAHandlerTakesTheCaseToTheBayAndPutsItBack(t *testing.T) {
	scenario := deliveryScenario(t, "routine-delivery")
	locker := maps.Tile{Row: 5, Col: 3}

	var inLockerAtStart, atBayCarrying, inLockerAfter bool
	scenario.Each = func(ctx *world.World, timeMs int64) {
		held := len(ctx.LockerHolds(locker)) > 0
		for _, e := range ctx.NpcCollection.Entities() {
			component, ok := ctx.RoutineComponentManager.GetComponent(e)
			if !ok {
				continue
			}

			carried := 0
			if inventory, ok := ctx.InventoryComponentManager.GetComponent(e); ok {
				for _, item := range inventory.Carried() {
					if object, ok := ctx.ObjectComponentManager.GetComponent(item); ok && object.Kind == world.ObjectCase {
						carried++
					}
				}
			}

			assert.Equal(t, 1, carried+len(ctx.LockerHolds(locker)), "the case is in one place at %dms", timeMs)

			switch {
			case timeMs == 8 && held:
				inLockerAtStart = true
			case component.Taken == 1 && component.Begun && carried == 1 && !held:
				atBayCarrying = true
			case component.Taken >= 3 && held:
				inLockerAfter = true
			}
		}
	}

	result := OnMap(maps.NewTestMap()).Run(scenario)
	assert.Empty(t, result.Problems)

	assert.True(t, inLockerAtStart, "in the locker at the start")
	assert.True(t, atBayCarrying, "in the handler's hands while it goes to the bay")
	assert.True(t, inLockerAfter, "in the locker again after the loop")
}

// A handler that has nothing to put in is refused, and goes on to take out what is there.
func TestARefusalAtTheLockerDoesNotStallTheLoop(t *testing.T) {
	result := OnMap(maps.NewTestMap()).Run(deliveryScenario(t, "routine-delivery-refused"))

	stops := stopsOf(t, result, "handler")
	require.GreaterOrEqual(t, len(stops), 9, "three steps a time round, three times")
	assert.Equal(t, []string{"stores", "stores", "the bay"}, stops[:3])
}

func TestADeliveryRunTwiceGivesTheSameSteps(t *testing.T) {
	for _, scenario := range DeliveryScenarios() {
		a := OnMap(maps.NewTestMap()).Run(scenario)
		b := OnMap(maps.NewTestMap()).Run(scenario)
		assert.Equal(t, a.Routines, b.Routines, scenario.Name)
	}
}
