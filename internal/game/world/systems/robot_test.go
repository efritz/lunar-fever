package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
)

// A robot is no scientist: it is not counted by the objective, cannot be infected, by poison
// or by Infect, and cannot be entered.
func TestARobotIsNoScientist(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(2, 8))
	world.Infect(ctx, player)
	robot := scene.AddRobot(maps.TileCenter(4, 3))

	assert.Equal(t, 1, ctx.Hosts().Total(), "the robot is not a host")
	assert.False(t, world.CanInfect(ctx, robot.Entity))
	assert.False(t, world.Infect(ctx, robot.Entity))
	assert.False(t, world.CanPossess(ctx, player, robot.Entity))

	world.Emit(ctx, motes.Poison, robot.Body().Position, 40)
	scene.Run(2000)

	assert.False(t, ctx.Infected(robot.Entity), "poison passes it by")
	assert.Equal(t, world.Won, ctx.Outcome(), "and the game is won with a robot uninfected")
}

// A robot sent from room A of the test map to room B goes through the door between them, which
// opens for it as for a scientist.
func TestARobotWalksThroughADoorWhenSent(t *testing.T) {
	scene := worldtest.NewTestMapScene()

	robot := scene.AddRobot(maps.TileCenter(3, 2))
	target := maps.TileCenter(3, 9)
	robot.Path.Target = &target

	scene.Run(10000)

	assert.Less(t, robot.Body().Position.Sub(target).Len(), float32(constants.TileSize), "the robot arrived in room B")
}
