package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A robot that is wrecked as it sweeps room B, with the player beside it, stops where it is and does
// nothing more: it flees nobody, sweeps nothing, keeps no routine, suspects nobody, takes up no motes,
// and opens no door. The game is won all the same.
func TestAWreckedRobotDoesNothing(t *testing.T) {
	scene := stillDust()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(12, 10))
	world.Infect(ctx, player)
	robot := scene.AddRobot(maps.TileCenter(3, 9))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)
	routine, ok := ctx.RoutineComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	scene.Run(2000)
	require.True(t, component.Sweeping, "it is sweeping")

	world.Damage(ctx, robot.Entity, ctx.Tuning.Robot.MaxHealth)
	require.True(t, ctx.Wrecked(robot.Entity))
	assert.Equal(t, constants.BodyRobotWreck, robot.Body().Name)

	// The player comes up beside it, and dust is put down under it
	playerBody, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	playerBody.Body.Position = robot.Body().Position.Add(maps.TileCenter(0, 1).Sub(maps.TileCenter(0, 0)).Muls(1.5))
	world.Emit(ctx, motes.Dust, robot.Body().Position, 10)

	at := robot.Body().Position
	scene.Run(5000, func() {
		_, fleeing := world.Fleeing(ctx, robot.Entity)
		require.False(t, fleeing, "it flees nobody")
	})

	assert.Less(t, robot.Body().Position.Sub(at).Len(), float32(1), "it lies where it was")
	assert.Equal(t, rooms.Outside, component.Room, "it cleans no room")
	assert.False(t, component.Sweeping)
	assert.Nil(t, routine.Own, "and keeps no routine")
	assert.Zero(t, world.Suspicion(ctx, robot.Entity), "it suspects nobody")
	assert.Equal(t, 10, ctx.Motes.Count(motes.Dust), "it takes up no motes")
	assert.Equal(t, 1, ctx.Hosts().Total())
	assert.Equal(t, world.Won, ctx.Outcome(), "and the game is won with a wreck in it")
}

// A wreck by a door does not open it, as a fallen scientist does not, where the robot would have.
func TestAWreckedRobotOpensNoDoor(t *testing.T) {
	opens := func(wrecked bool) int {
		scene := worldtest.NewTestMapScene()
		ctx := scene.World

		// Beside the door from room A to room B, on room A's side
		robot := scene.AddRobot(maps.TileCenter(3, 5))
		if wrecked {
			world.Damage(ctx, robot.Entity, ctx.Tuning.Robot.MaxHealth)
		}

		opened := 0
		ctx.DoorOpened.Subscribe(func(world.DoorOpenedEvent) { opened++ })
		scene.Run(100)

		return opened
	}

	require.Positive(t, opens(false), "a robot there opens the door")
	assert.Zero(t, opens(true), "and a wreck does not")
}

// A charge that goes off beside a robot wrecks it, and one that goes off out of the reach of its
// blast leaves it whole.
func TestTheBlastOfAChargeWrecksARobotNearIt(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	near := scene.AddRobot(maps.TileCenter(3, 2))
	far := scene.AddRobot(maps.TileCenter(12, 10))

	charge := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(3, 3))
	require.True(t, world.Detonate(ctx, charge))

	assert.True(t, ctx.Wrecked(near.Entity), "the robot a tile from the charge is wrecked")
	assert.False(t, ctx.Wrecked(far.Entity), "and the one in another room is whole")
}
