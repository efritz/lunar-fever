package systems_test

import (
	"testing"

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
