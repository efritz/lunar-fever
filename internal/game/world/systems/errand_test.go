package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runUntil updates a world in whole steps until done holds, and fails if it does not within ms.
func runUntil(t *testing.T, manager *system.Manager, ms int64, done func() bool) {
	t.Helper()

	for elapsed := int64(0); !done(); elapsed += constants.StepMs {
		require.Less(t, elapsed, ms, "not within %d ms", ms)
		manager.Process(constants.StepMs)
	}
}

// runUntilScene is runUntil over the systems of a scene.
func runUntilScene(t *testing.T, scene *worldtest.Scene, ms int64, done func() bool) {
	t.Helper()
	runUntil(t, scene.Systems, ms, done)
}

// defaultHandler returns the freight handler of the default level, and its routine.
func defaultHandler(t *testing.T, ctx *world.World) (entity.Entity, *world.RoutineComponent) {
	t.Helper()

	for _, e := range ctx.NpcCollection.Entities() {
		if routine, ok := ctx.RoutineComponentManager.GetComponent(e); ok && routine.KnownRole && routine.Role == world.RoleFreightHandler {
			return e, routine
		}
	}

	require.FailNow(t, "the default level has no freight handler")

	return entity.Entity{}, nil
}

// The default level's freight handler, sent on an errand on its way to the hangar, walks there,
// stands its dwell, and goes back to the hangar step it left, and not to the head of its loop.
func TestAHandlerSentOnAnErrandGoesBackToTheStepItLeft(t *testing.T) {
	ctx, manager, _ := populatedDefaultLevel(t)
	handler, routine := defaultHandler(t, ctx)
	path, ok := npc.NewComponents(ctx).GetComponent(handler)
	require.True(t, ok)

	runUntil(t, manager, 60_000, func() bool { return routine.Cursor[0] == 1 && path.Target != nil })

	body, ok := ctx.PhysicsComponentManager.GetComponent(handler)
	require.True(t, ok)

	// A tile it has just walked through, behind it on its way
	errandPoint := body.Body.Position
	for range 60 {
		manager.Process(constants.StepMs)
	}
	require.Equal(t, 1, routine.Cursor[0])
	require.Greater(t, body.Body.Position.Sub(errandPoint).Len(), float32(constants.TileSize/2), "it has walked on")
	require.True(t, npc.SendOnErrand(ctx, handler, errandPoint, 1500))
	taken := routine.Taken

	manager.Process(constants.StepMs)
	assert.True(t, world.RoutineInterrupted(ctx, handler), "the errand holds the loop")

	runUntil(t, manager, 30_000, func() bool { return npc.ErrandOf(ctx, handler) == npc.ErrandStanding })
	assert.True(t, world.RoutineInterrupted(ctx, handler), "the errand holds the loop")
	assert.Equal(t, 1, routine.Cursor[0])

	runUntil(t, manager, 5_000, func() bool { return npc.ErrandOf(ctx, handler) == npc.ErrandDone })
	manager.Process(constants.StepMs)

	assert.False(t, world.RoutineInterrupted(ctx, handler))
	assert.Equal(t, 1, routine.Cursor[0], "it goes on at the step it was at")
	assert.Equal(t, taken, routine.Taken, "and no step was taken or given up for it")
	require.NotNil(t, path.Target, "on its way to the hangar again")

	runUntil(t, manager, 60_000, func() bool { return routine.Cursor[0] == 2 })
	expected, ok := world.Expectation(ctx, handler)
	require.True(t, ok)
	assert.Equal(t, "stores (put in)", expected.Stop.Name, "and the loop goes on from the hangar")
}

func TestAnErrandToAPlaceThatCannotBeReachedIsRefusedAtOnce(t *testing.T) {
	scene, actor, routine := handlerScene(t, 1)
	scene.Run(200)
	require.NotNil(t, actor.Path.Target)
	before := actor.Path.Target

	closet := maps.TileCenter(11, 1)
	assert.False(t, npc.SendOnErrand(scene.World, actor.Entity, closet, 1000))
	assert.Equal(t, npc.ErrandRefused, npc.ErrandOf(scene.World, actor.Entity))
	assert.Equal(t, before, actor.Path.Target, "it is not moved")

	scene.Run(200)
	assert.False(t, world.RoutineInterrupted(scene.World, actor.Entity), "and the routine goes on")
	assert.Equal(t, []int{1}, routine.Cursor)
}

func TestAnNpcMadeWaryOnItsErrandDropsIt(t *testing.T) {
	scene, actor, routine := handlerScene(t, 1)
	scene.Run(200)

	require.True(t, npc.SendOnErrand(scene.World, actor.Entity, maps.TileCenter(4, 3), 1000))
	scene.Run(100)
	require.Equal(t, npc.ErrandWalking, npc.ErrandOf(scene.World, actor.Entity))
	require.True(t, world.RoutineInterrupted(scene.World, actor.Entity))

	suspicion, ok := scene.World.SuspicionComponentManager.GetComponent(actor.Entity)
	require.True(t, ok)
	suspicion.Level, suspicion.Wary = scene.World.Tuning.Suspicion.WaryAt*1000, true

	scene.Run(32)
	assert.Equal(t, npc.ErrandDropped, npc.ErrandOf(scene.World, actor.Entity))
	assert.False(t, world.RoutineInterrupted(scene.World, actor.Entity))
	assert.Equal(t, []int{1}, routine.Cursor, "the routine goes on at its step")
	require.NotNil(t, actor.Path.Target)
	assert.Equal(t, maps.TileCenter(routineB.Tile.Row, routineB.Tile.Col), *actor.Path.Target, "sent to its stop again")
}

func TestAnOrderDuringAnErrandBreaksTheLoopAndItResetsAsToday(t *testing.T) {
	scene, actor, routine := handlerScene(t, 2)
	scene.Run(200)

	require.True(t, npc.SendOnErrand(scene.World, actor.Entity, maps.TileCenter(4, 3), 1000))
	scene.Run(100)

	npc.SendTo(scene.World, maps.TileCenter(3, 3))
	scene.Run(32)
	assert.Equal(t, npc.ErrandDropped, npc.ErrandOf(scene.World, actor.Entity))
	assert.True(t, routine.Broken, "the click breaks the loop, as any order that is not the routine's")

	runUntilScene(t, scene, 20_000, func() bool { return !routine.Broken })
	assert.Equal(t, []int{0}, routine.Cursor, "and it resets to the head")
}

// An errand told as work while the routine walks to the work of its own step is the errand's, and not
// taken as the step's: the routine waits it out, and tells its own work again.
func TestWorkToldAsAnErrandIsNotTakenAsTheWorkOfTheStep(t *testing.T) {
	scene, actor, routine := handlerScene(t, 1)
	terminal := maps.Tile{Row: 4, Col: 3}
	require.NoError(t, scene.World.AddTerminal(terminal))
	scene.Run(200)

	thing := world.Interactable{Kind: world.InteractableTerminal, Tile: terminal, Position: maps.TileCenter(terminal.Row, terminal.Col)}
	require.True(t, npc.TellOnErrand(scene.World, actor.Entity, thing, world.ActionLookUp, 800))
	assert.True(t, actor.Path.Work.Errand)

	runUntilScene(t, scene, 20_000, func() bool { return npc.ErrandOf(scene.World, actor.Entity) == npc.ErrandStanding })
	assert.Equal(t, npc.WorkDone, actor.Path.Work.State, "the world did the work of the errand")
	assert.Equal(t, []int{1}, routine.Cursor, "and the routine did not count it as its own")

	runUntilScene(t, scene, 2_000, func() bool { return npc.ErrandOf(scene.World, actor.Entity) == npc.ErrandDone })
	scene.Run(32)
	assert.Equal(t, []int{1}, routine.Cursor)
	require.NotNil(t, actor.Path.Target)
	assert.Equal(t, maps.TileCenter(routineB.Tile.Row, routineB.Tile.Col), *actor.Path.Target, "back to the step it left")
}

// An npc that keeps no routine is sent on an errand alike, and stands when it is over.
func TestAScientistWithNoRoutineRunsAnErrand(t *testing.T) {
	scene, _, _ := handlerScene(t, 0)
	scientist := scene.AddNpc(maps.TileCenter(4, 2))

	require.True(t, npc.SendOnErrand(scene.World, scientist.Entity, maps.TileCenter(4, 9), 500))
	runUntilScene(t, scene, 20_000, func() bool { return npc.ErrandOf(scene.World, scientist.Entity) == npc.ErrandDone })

	assert.Less(t, scientist.Body().Position.Sub(maps.TileCenter(4, 9)).Len(), float32(constants.TileSize))
	assert.Nil(t, scientist.Path.Target)
}
