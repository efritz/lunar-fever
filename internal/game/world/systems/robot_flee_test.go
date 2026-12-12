package systems_test

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A robot with the body the player controls far away, behind the walls of another room, or with no
// player at all, sweeps and never flees.
func TestARobotWithThePlayerFarAwaySweepsAndDoesNotFlee(t *testing.T) {
	for name, player := range map[string]bool{"far away": true, "no player": false} {
		t.Run(name, func(t *testing.T) {
			scene := worldtest.NewTestMapScene()
			ctx := scene.World
			if player {
				world.Infect(ctx, world.CreatePlayer(ctx, maps.TileCenter(12, 10)))
			}

			robot := scene.AddRobot(maps.TileCenter(4, 3))
			component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
			require.True(t, ok)

			scene.Run(30000, func() {
				require.False(t, component.Fleeing)
			})
			assert.Contains(t, component.Cleaned, ctx.Rooms.At(4, 3), "it swept room A")
		})
	}
}

// The body the player controls stands in room B, two tiles from a robot that is sweeping it. The
// robot flees it, and is calm within a few seconds: out of its calm reach, or cornered against the
// east wall of the room. It leaves room B to the body, and when the body is gone it comes back and
// sweeps the room to the end.
func TestARobotFleesTheControlledBodyAndGoesOnWhenClear(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	robot := scene.AddRobot(maps.TileCenter(3, 9))
	player := world.CreatePlayer(ctx, maps.TileCenter(3, 7))
	world.Infect(ctx, player)
	playerBody, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	fled := false
	scene.Run(4000, func() {
		if from, fleeing := world.Fleeing(ctx, robot.Entity); fleeing {
			fled = true
			assert.Equal(t, player, from)
		}
	})

	assert.True(t, fled, "the robot fled")
	assert.False(t, component.Fleeing, "and is calm")
	assert.True(t, component.Cornered, "cornered, since it cannot get out of the reach of its calm in room B")
	assert.Greater(t, robot.Body().Position.Sub(playerBody.Body.Position).Len(), maps.TileCenter(3, 9).Sub(maps.TileCenter(3, 7)).Len(), "further from the body than it was")

	roomB := ctx.Rooms.At(3, 9)
	assert.NotEqual(t, roomB, component.Room, "it has left room B to the body")

	// The body is taken into the sealed closet, where the robot never sees it
	playerBody.Body.Position = maps.TileCenter(11, 1)
	cameBack, finished := false, false
	scene.Run(120000, func() {
		require.False(t, component.Fleeing)
		if component.Room == roomB && component.Sweeping {
			cameBack = true
		}
		if cameBack && component.Room != roomB && slices.Contains(component.Cleaned, roomB) {
			finished = true
		}
	})

	assert.False(t, component.Cornered, "it is no longer cornered")
	assert.True(t, cameBack, "it came back to room B")
	assert.True(t, finished, "and swept it to the end")
}

// The player comes up beside a robot that is sweeping room A, so that it flees, and goes away: the
// robot is sweeping again once it is calm.
func TestARobotGoesBackToSweepingWhenThePlayerLeaves(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(12, 10))
	world.Infect(ctx, player)
	body, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	robot := scene.AddRobot(maps.TileCenter(4, 3))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	scene.Run(2000)
	require.True(t, component.Sweeping)

	body.Body.Position = robot.Body().Position.Add(maps.TileCenter(0, 1).Sub(maps.TileCenter(0, 0)))
	scene.Run(500)
	require.True(t, component.Fleeing, "it flees the player beside it")

	body.Body.Position = maps.TileCenter(12, 10)
	scene.Run(1000)
	assert.False(t, component.Fleeing, "it is calm once the player has gone")
	assert.True(t, component.Sweeping, "and sweeping again")
	assert.Equal(t, ctx.Rooms.At(4, 3), component.Room, "the room it was sweeping")
}

// The player stands still in the middle of room B while a robot sweeps it. The robot flees once and
// leaves the room to the player: it does not go back and forth between the player and the edge of
// its calm, does not come back to room B while the player is there, and sweeps other rooms.
func TestARobotLeavesAPlayerWhoStaysAndFleesOnce(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	world.Infect(ctx, world.CreatePlayer(ctx, maps.TileCenter(3, 8)))
	robot := scene.AddRobot(maps.TileCenter(1, 10))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	roomA, roomB := ctx.Rooms.At(4, 3), ctx.Rooms.At(3, 8)
	flights, was, left, sweptA := 0, false, false, false
	scene.Run(60000, func() {
		if component.Fleeing && !was {
			flights++
		}
		was = component.Fleeing

		if component.Room != roomB {
			left = true
		} else if left {
			require.False(t, component.Sweeping, "it does not come back to sweep room B while the player is there")
		}
		if slices.Contains(component.Cleaned, roomA) {
			sweptA = true
		}
	})

	assert.LessOrEqual(t, flights, 1, "it fled at most once")
	assert.True(t, left, "it left room B")
	assert.True(t, sweptA, "and swept room A")
}
