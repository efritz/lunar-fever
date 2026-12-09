package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	stopA = Stop{Name: "stores", Tile: maps.Tile{Row: 1, Col: 9}, DwellMs: 1000}
	stopB = Stop{Name: "the bay", Tile: maps.Tile{Row: 4, Col: 9}, DwellMs: 2000}
	stopC = Stop{Name: "the bench", Tile: maps.Tile{Row: 3, Col: 9}, DwellMs: 500}
)

// handlerAt makes a world with a loop of three stops for the freight handler, and a scientist
// with its badge and a cursor that begins at a step.
func handlerAt(t *testing.T, cursor ...int) (*World, *RoutineComponent, func() (Expected, bool)) {
	t.Helper()

	ctx := newTestScene().ctx
	require.NoError(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: stopA}, {Stop: stopB}, {Stop: stopC}}}))

	body := CreatePlayer(ctx, maps.TileCenter(stopA.Tile.Row, stopA.Tile.Col))
	GiveBadge(ctx, body, RoleFreightHandler)
	component := &RoutineComponent{Cursor: cursor}
	ctx.RoutineComponentManager.AddComponent(body, component)

	return ctx, component, func() (Expected, bool) { return Expectation(ctx, body) }
}

func TestExpectationIsTheStopTheCursorIsAt(t *testing.T) {
	_, component, expect := handlerAt(t, 0)

	expected, ok := expect()
	require.True(t, ok)
	assert.Equal(t, RoleFreightHandler, expected.Role)
	assert.Equal(t, stopA, expected.Stop)
	assert.Equal(t, stopB, expected.Next)
	assert.Zero(t, expected.Distance, "the body stands on the middle of the first stop")

	component.Cursor = []int{1}
	expected, _ = expect()
	assert.Equal(t, stopB, expected.Stop)
	assert.Equal(t, stopC, expected.Next)
	assert.Greater(t, expected.Distance, float32(0))
}

func TestTheLoopWrapsAroundFromTheLastStopToTheFirst(t *testing.T) {
	_, component, expect := handlerAt(t, 2)

	expected, _ := expect()
	assert.Equal(t, stopC, expected.Stop)
	assert.Equal(t, stopA, expected.Next)

	// Where a body begins is wrapped round the steps, so a crowd can be given any number
	component.Cursor = []int{4}
	expected, _ = expect()
	assert.Equal(t, stopB, expected.Stop)

	component.Cursor = nil
	expected, _ = expect()
	assert.Equal(t, stopA, expected.Stop, "a body with no cursor is at the first step")
}

func TestAScheduleNestsAndTheCursorHasAnIndexForEachLevel(t *testing.T) {
	ctx := newTestScene().ctx
	day := &Routine{Steps: []Step{{Stop: stopA}, {Stop: stopB}}}
	night := &Routine{Steps: []Step{{Stop: stopC}}}
	require.NoError(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{
		{Routine: day, SpanMs: 60_000},
		{Routine: night, SpanMs: 30_000},
	}}))

	routine, ok := ctx.RoutineOf(RoleFreightHandler)
	require.True(t, ok)

	stop, next := routine.at([]int{0, 1})
	assert.Equal(t, stopB, stop)
	assert.Equal(t, stopA, next, "the stop after the last of the day is the first of the day: the phase is a loop, and the clock moves it to the night")

	stop, _ = routine.at([]int{1})
	assert.Equal(t, stopC, stop)

	stop, _ = routine.at([]int{0})
	assert.Equal(t, stopA, stop, "a cursor that stops at a phase is at the first step of it")

	assert.Equal(t, []string{"stores", "the bay", "the bench"}, routine.StopNames())
}

func TestABodyWithNoRoutineHasNoExpectation(t *testing.T) {
	ctx := newTestScene().ctx
	scientist := otherScientist(ctx)

	_, ok := Expectation(ctx, scientist)
	assert.False(t, ok, "no component")

	ctx.RoutineComponentManager.AddComponent(scientist, NewRoutineComponent(0))
	_, ok = Expectation(ctx, scientist)
	assert.False(t, ok, "the role keeps no routine")
}

func TestARoutineIsRefusedForWhatIsWrongWithIt(t *testing.T) {
	ctx := newTestScene().ctx
	wall := Stop{Name: "wall", Tile: maps.Tile{Row: 0, Col: 0}}

	require.False(t, ctx.TileMap.GetBit(wall.Tile.Row, wall.Tile.Col, maps.FloorBit), "the test needs a wall")

	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler}), "no steps")
	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: wall}}}), "a stop in a wall")
	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Routine: &Routine{Steps: []Step{{Stop: stopA}}}}}}), "a phase of no time")
	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: stopA, SpanMs: 5}}}), "a stop with a span")
	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Routine: &Routine{Steps: []Step{{Stop: wall}}}, SpanMs: 5}}}), "a stop in a wall, nested")
	_, ok := ctx.RoutineOf(RoleFreightHandler)
	assert.False(t, ok, "none of them was added")

	require.NoError(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: stopA}}}))
	assert.Error(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: stopB}}}), "a role keeps one")
}

func TestTheTerminalListsWhereARoleGoes(t *testing.T) {
	ctx := newTestScene().ctx
	assert.Contains(t, RoleListing(ctx), "Freight handler: 0 in the base, goes anywhere")

	require.NoError(t, ctx.AddRoutine(Routine{Role: RoleFreightHandler, Steps: []Step{{Stop: stopA}, {Stop: stopB}, {Stop: stopA}}}))
	assert.Contains(t, RoleListing(ctx), "Freight handler: 0 in the base, goes stores, the bay")
	assert.Contains(t, RoleListing(ctx)[0], "Scientist")
}

func TestNextGoesOnRoundTheInnermostLoopAndStartsTheStepAfresh(t *testing.T) {
	day := &Routine{Steps: []Step{{Stop: stopA}, {Stop: stopB}}}
	night := &Routine{Steps: []Step{{Stop: stopC}}}
	schedule := &Routine{Role: RoleFreightHandler, Steps: []Step{{Routine: day, SpanMs: 100}, {Routine: night, SpanMs: 100}}}

	component := &RoutineComponent{ElapsedMs: 5, StepMs: 9, RetryMs: 3, Begun: true}

	// No cursor is the first step of the first phase
	component.Next(schedule)
	assert.Equal(t, []int{0, 1}, component.Cursor)
	assert.Equal(t, stopB, schedule.StopAt(component.Cursor))
	assert.Zero(t, component.ElapsedMs+component.StepMs+component.RetryMs)
	assert.False(t, component.Begun)
	assert.Equal(t, int64(1), component.Taken)

	// The last step of a phase goes round to its first, and stays in it: the clock changes phase
	component.Next(schedule)
	assert.Equal(t, []int{0, 0}, component.Cursor)
}
