package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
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

// Two npcs told to take out of one locker both do, whether the second stops by the doorway
// beside the locker, or beside the locker with the first still standing at its place.
func TestTwoNpcsAtOneLockerTakeTurns(t *testing.T) {
	locker := maps.Tile{Row: 5, Col: 3}

	for _, starts := range [][2]maps.Tile{
		{{Row: 4, Col: 3}, {Row: 5, Col: 2}},
		{{Row: 4, Col: 3}, {Row: 5, Col: 4}},
		{{Row: 5, Col: 1}, {Row: 5, Col: 2}},
		{{Row: 2, Col: 3}, {Row: 5, Col: 4}},
		{{Row: 3, Col: 1}, {Row: 5, Col: 2}},
	} {
		done := map[entity.Entity]int64{}
		told := false

		scenario := Scenario{
			Name: "locker-pair", Start: maps.TileCenter(starts[0].Row, starts[0].Col), DurationMs: 30000,
			Base:   level.Level{Lockers: []maps.Tile{locker}},
			Setup:  func(ctx *world.World) { ctx.Stock(locker, world.ObjectCase); ctx.Stock(locker, world.ObjectCase) },
			Others: []Actor{{Name: "second", Start: maps.TileCenter(starts[1].Row, starts[1].Col), Behavior: npc.BehaviorReroute}},
			Each: func(ctx *world.World, timeMs int64) {
				target := world.Interactable{Kind: world.InteractableLocker, Position: maps.TileCenter(locker.Row, locker.Col), Tile: locker}
				for _, e := range ctx.NpcCollection.Entities() {
					if !told {
						require.True(t, npc.Tell(ctx, e, target, world.ActionRetrieve))
						continue
					}

					if path, _ := npc.NewComponents(ctx).GetComponent(e); path.Work.State == npc.WorkDone {
						if _, ok := done[e]; !ok {
							done[e] = timeMs
						}
					}
				}
				told = true
			},
		}

		OnMap(maps.NewTestMap()).Run(scenario)

		assert.Len(t, done, 2, "both take a case out, from %v", starts)
		for _, ms := range done {
			assert.Less(t, ms, int64(10000), "and do not wait out the work timeout, from %v", starts)
		}
	}
}
