package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	routineA = world.Stop{Name: "a", Tile: maps.Tile{Row: 1, Col: 2}, DwellMs: 400}
	routineB = world.Stop{Name: "b", Tile: maps.Tile{Row: 1, Col: 8}, DwellMs: 400}
	routineC = world.Stop{Name: "c", Tile: maps.Tile{Row: 3, Col: 8}, DwellMs: 400}
)

// handlerScene is the test map with a loop of three stops for the freight handler, and a handler at
// the first of them, at a step.
func handlerScene(t *testing.T, step int) (*worldtest.Scene, *worldtest.Actor, *world.RoutineComponent) {
	t.Helper()

	scene := worldtest.NewTestMapScene()
	require.NoError(t, scene.World.AddRoutine(world.Routine{Role: world.RoleFreightHandler, Steps: []world.Step{{Stop: routineA}, {Stop: routineB}, {Stop: routineC}}}))

	entity := npc.Create(scene.World, npc.Spawn{Position: maps.TileCenter(routineA.Tile.Row, routineA.Tile.Col+1), Role: world.RoleFreightHandler, StartStep: step})
	actor := &worldtest.Actor{Entity: entity}
	actor.Component, _ = scene.World.PhysicsComponentManager.GetComponent(entity)
	actor.Path, _ = npc.NewComponents(scene.World).GetComponent(entity)

	component, ok := scene.World.RoutineComponentManager.GetComponent(entity)
	require.True(t, ok)

	return scene, actor, component
}

func TestAHandlerGoesRoundItsLoopOnTheRealUpdate(t *testing.T) {
	scene, _, routine := handlerScene(t, 0)

	seen := map[int]bool{}
	scene.Run(40_000, func() { seen[routine.Cursor[0]] = true })

	assert.Equal(t, map[int]bool{0: true, 1: true, 2: true}, seen)
	assert.Greater(t, routine.Taken, int64(3))
}

func TestAnInterruptionHoldsTheRoutineOffAndItResetsToTheHead(t *testing.T) {
	scene, actor, routine := handlerScene(t, 1)

	scene.Run(200)
	require.Equal(t, []int{1}, routine.Cursor)
	require.NotNil(t, actor.Path.Target, "on its way to b")

	require.True(t, world.InterruptRoutine(scene.World, actor.Entity, 1000))
	assert.True(t, world.RoutineInterrupted(scene.World, actor.Entity))

	before := actor.Path.Target
	scene.Run(800)
	assert.Equal(t, []int{1}, routine.Cursor, "held off, and not a step further")
	assert.Equal(t, before, actor.Path.Target, "and not sent anywhere new")

	scene.Run(400)
	assert.False(t, world.RoutineInterrupted(scene.World, actor.Entity))
	assert.Equal(t, []int{0}, routine.Cursor, "it resets to the head of the loop, and does not go back to the step it was at")

	assert.False(t, world.InterruptRoutine(scene.World, scene.AddNpc(maps.TileCenter(4, 4)).Entity, 100), "an npc with no routine has none to hold off")
}

func TestResumingEndsAnInterruptionAtOnce(t *testing.T) {
	scene, actor, routine := handlerScene(t, 2)

	require.True(t, world.InterruptRoutine(scene.World, actor.Entity, 60_000))
	scene.Run(100)
	assert.Equal(t, []int{2}, routine.Cursor)

	require.True(t, world.ResumeRoutine(scene.World, actor.Entity))
	scene.Run(40)
	assert.Equal(t, []int{0}, routine.Cursor)
	assert.False(t, world.ResumeRoutine(scene.World, actor.Entity), "nothing to end")
}

func TestAnOrderThatWasNotTheRoutinesBreaksTheLoopAndItResetsAfterwards(t *testing.T) {
	scene, actor, routine := handlerScene(t, 2)

	scene.Run(200)
	require.Equal(t, []int{2}, routine.Cursor)

	// Sent to a place of its own by whatever gives orders
	npc.SendTo(scene.World, maps.TileCenter(3, 3))
	scene.Run(16)
	assert.True(t, world.RoutineInterrupted(scene.World, actor.Entity))

	for elapsed := 0; actor.Path.Target != nil; elapsed++ {
		require.Less(t, elapsed, 1000, "the npc never arrived")
		scene.Run(16)
		assert.Equal(t, []int{2}, routine.Cursor, "the loop does not go on while it walks")
	}

	// It has no target now, and waits the tuning's time before it resets
	scene.Run(scene.World.Tuning.Routines.ResumeMs / 2)
	assert.Equal(t, []int{2}, routine.Cursor)

	scene.Run(scene.World.Tuning.Routines.ResumeMs)
	assert.False(t, world.RoutineInterrupted(scene.World, actor.Entity))
	assert.Equal(t, []int{0}, routine.Cursor, "the head of the loop, and not the step it was at")

	scene.Run(20_000)
	assert.Greater(t, routine.Taken, int64(2), "and it goes round again")
}

func TestAFallenOrInfectedHandlerIsNotWalked(t *testing.T) {
	scene, actor, routine := handlerScene(t, 0)

	world.Infect(scene.World, actor.Entity)
	scene.Run(5000)
	assert.Equal(t, int64(0), routine.Taken)
	assert.False(t, routine.Begun, "an infected npc is the fever's, and keeps no human's loop")

	scene2, actor2, routine2 := handlerScene(t, 0)
	world.Damage(scene2.World, actor2.Entity, 1000)
	scene2.Run(5000)
	assert.Equal(t, int64(0), routine2.Taken)
}

func TestAClickOrdersTheInfectedAndLeavesTheHumansToTheirRoutines(t *testing.T) {
	scene, human, _ := handlerScene(t, 0)
	host := scene.AddNpc(maps.TileCenter(4, 4))
	world.Infect(scene.World, host.Entity)

	target := maps.TileCenter(3, 3)
	npc.OrderTo(scene.World, target)

	require.NotNil(t, host.Path.Target)
	assert.Equal(t, target, *host.Path.Target)
	assert.Nil(t, human.Path.Target, "a human that is not infected is not ordered")

	npc.SendTo(scene.World, target)
	require.NotNil(t, human.Path.Target, "the console herds every npc")
}

// scheduleScene is a handler whose routine is a schedule: a day of two stops that holds for twenty
// seconds of the clock, and a night of one that holds for ten.
func scheduleScene(t *testing.T) (*worldtest.Scene, *worldtest.Actor, *world.RoutineComponent) {
	t.Helper()

	scene := worldtest.NewTestMapScene()
	day := &world.Routine{Steps: []world.Step{{Stop: routineA}, {Stop: routineB}}}
	night := &world.Routine{Steps: []world.Step{{Stop: routineC}}}
	require.NoError(t, scene.World.AddRoutine(world.Routine{Role: world.RoleFreightHandler, Steps: []world.Step{
		{Routine: day, SpanMs: 20_000},
		{Routine: night, SpanMs: 10_000},
	}}))

	entity := npc.Create(scene.World, npc.Spawn{Position: maps.TileCenter(routineA.Tile.Row, routineA.Tile.Col+1), Role: world.RoleFreightHandler})
	actor := &worldtest.Actor{Entity: entity}
	actor.Component, _ = scene.World.PhysicsComponentManager.GetComponent(entity)
	actor.Path, _ = npc.NewComponents(scene.World).GetComponent(entity)

	component, ok := scene.World.RoutineComponentManager.GetComponent(entity)
	require.True(t, ok)

	return scene, actor, component
}

func TestAScheduleMovesEveryNpcToTheLoopOfThePhaseTheClockIsAt(t *testing.T) {
	scene, actor, routine := scheduleScene(t)

	scene.Run(1000)
	assert.Equal(t, 0, routine.Cursor[0], "the day")

	require.True(t, scene.World.SetClock(20_500))
	scene.Run(200)
	require.Equal(t, 1, routine.Cursor[0], "the clock is at the night")
	expected, ok := world.Expectation(scene.World, actor.Entity)
	require.True(t, ok)
	assert.Equal(t, routineC, expected.Stop)

	scene.Run(8000)
	assert.Less(t, actor.Body().Position.Sub(maps.TileCenter(routineC.Tile.Row, routineC.Tile.Col)).Len(), float32(60), "it has walked to the stop of the night")

	// The day comes round again, and it begins at the head of the loop
	require.True(t, scene.World.SetClock(30_100))
	scene.Run(200)
	assert.Equal(t, []int{0}, routine.Cursor[:1])
	expected, _ = world.Expectation(scene.World, actor.Entity)
	assert.Equal(t, routineA, expected.Stop)
}

func TestANestedScheduleFollowsTheClockAtEveryLevel(t *testing.T) {
	schedule := &world.Routine{Steps: []world.Step{
		{Routine: &world.Routine{Steps: []world.Step{
			{Routine: &world.Routine{Steps: []world.Step{{Stop: routineA}}}, SpanMs: 100},
			{Routine: &world.Routine{Steps: []world.Step{{Stop: routineB}}}, SpanMs: 300},
		}}, SpanMs: 400},
		{Routine: &world.Routine{Steps: []world.Step{{Stop: routineC}}}, SpanMs: 600},
	}}
	component := &world.RoutineComponent{}

	assert.True(t, component.FollowClock(schedule, 150))
	assert.Equal(t, []int{0, 1}, component.Cursor, "the first phase of the first level, and its second")
	assert.False(t, component.FollowClock(schedule, 399))
	assert.True(t, component.FollowClock(schedule, 400))
	assert.Equal(t, []int{1}, component.Cursor)
	assert.True(t, component.FollowClock(schedule, 1050))
	assert.Equal(t, []int{0, 0}, component.Cursor, "round again, in the first of the first")
}

func TestABodyThePlayerLeavesKeepsAnAutopilotAndTheOneItEntersKeepsNone(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(3, 2))
	require.True(t, world.Infect(ctx, player))
	other := scene.AddNpc(maps.TileCenter(3, 4))
	require.True(t, world.Infect(ctx, other.Entity))

	require.True(t, world.Possess(ctx, player, other.Entity))

	left, ok := ctx.RoutineComponentManager.GetComponent(player)
	require.True(t, ok, "the body that was left has a routine of its own")
	require.NotNil(t, left.Own)
	assert.Greater(t, len(left.Own.Steps), 1)

	start := ctx.PhysicsComponentManager
	body, _ := start.GetComponent(player)
	from := body.Body.Position

	scene.Run(30_000)
	assert.Greater(t, left.Taken, int64(2), "it goes round, and does not stand where it was left")
	assert.NotEqual(t, from, body.Body.Position)

	if entered, ok := ctx.RoutineComponentManager.GetComponent(other.Entity); ok {
		assert.Nil(t, entered.Own, "the body the player holds keeps no autopilot")
	}

	// Taking the body again ends it
	require.True(t, world.Possess(ctx, other.Entity, player))
	assert.Nil(t, left.Own)
	_, ok = world.Expectation(ctx, player)
	assert.False(t, ok)
}

// The body the player holds is not walked, and its cursor goes on when the player has stood at the
// stop of its step for the dwell: what the person would be doing next is the step the player is at.
func TestTheBodyThePlayerHoldsGoesOnToTheNextStepWhenItHasStoodAtTheStop(t *testing.T) {
	scene, host, routine := handlerScene(t, 0)
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(4, 4))
	require.True(t, world.Infect(ctx, player))
	world.Infect(ctx, host.Entity)
	require.True(t, world.Possess(ctx, player, host.Entity))

	held, ok := ctx.Controlled()
	require.True(t, ok)
	require.Equal(t, host.Entity, held)

	// Not at the stop of its step: it does not go on
	host.Body().Position = maps.TileCenter(routineB.Tile.Row, routineB.Tile.Col)
	scene.Run(3000)
	assert.Equal(t, []int{0}, routine.Cursor)
	assert.Nil(t, host.Path.Target, "and it is not walked")

	host.Body().Position = maps.TileCenter(routineA.Tile.Row, routineA.Tile.Col)
	scene.Run(routineA.DwellMs + 200)
	assert.Equal(t, []int{1}, routine.Cursor, "it stood at the stop, and the step is done")

	expected, ok := world.Expectation(ctx, host.Entity)
	require.True(t, ok)
	assert.Equal(t, routineB, expected.Stop)
	assert.Equal(t, routineC, expected.Next)
	assert.Contains(t, world.RoleListing(ctx)[1], "; you are at b, and then c")
}

// The handlers of the default level go round their loop for good: each is seen at the locker and at
// the hangar over and over, and none stands at one place for a minute, which two handlers that
// found no case to take once did, at the hangar, for as long as the run went on.
func TestTheHandlersOfTheDefaultLevelGoRoundTheirLoop(t *testing.T) {
	ctx, manager, _ := populatedDefaultLevel(t)
	locker := maps.Tile{Row: 25, Col: 41}

	type watch struct {
		body           *physics.PhysicsComponent
		region         int
		changes        int
		lastMovedAtMs  int64
		longestStandMs int64
	}

	var handlers []*watch
	for _, e := range ctx.NpcCollection.Entities() {
		if _, ok := ctx.RoutineComponentManager.GetComponent(e); ok && !ctx.IsRobot(e) {
			body, _ := ctx.PhysicsComponentManager.GetComponent(e)
			handlers = append(handlers, &watch{body: body, region: -1})
		}
	}
	require.Len(t, handlers, 2)

	// The hangar is north of row 22 of the map, and the concourse south of it
	regionOf := func(w *watch) int {
		if w.body.Body.Position.Y < 22*constants.TileSize {
			return 0
		}

		return 1
	}

	away := false
	for elapsed := int64(0); elapsed < 300_000; elapsed += constants.StepMs {
		manager.Process(constants.StepMs)
		away = away || len(ctx.LockerHolds(locker)) == 0

		for _, w := range handlers {
			if region := regionOf(w); region != w.region {
				w.region = region
				w.changes++
				w.lastMovedAtMs = elapsed
			}

			w.longestStandMs = max(w.longestStandMs, elapsed-w.lastMovedAtMs)
		}
	}

	assert.True(t, away, "the case was out of the locker at some time")
	for i, w := range handlers {
		assert.GreaterOrEqual(t, w.changes, 5, "handler %d went between the hangar and the concourse again and again", i)
		assert.Less(t, w.longestStandMs, int64(120_000), "handler %d was not in one half of the base for two minutes", i)
	}
}
