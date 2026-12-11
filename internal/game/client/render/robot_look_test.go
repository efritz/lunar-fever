package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
)

// A robot is drawn whole until it is destroyed, and then as its wreck, which is drawn a little
// wider for the pieces that lie apart.
func TestARobotIsDrawnAsItsWreckOnceDestroyed(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	robot := scene.AddRobot(maps.TileCenter(3, 3))

	assert.Equal(t, robotLook{Half: robotHalfSize}, robotLookOf(scene.World, robot.Entity))

	world.Damage(scene.World, robot.Entity, scene.World.Tuning.Robot.MaxHealth/2)
	assert.False(t, robotLookOf(scene.World, robot.Entity).Wreck, "a robot that is hurt is whole")

	world.Damage(scene.World, robot.Entity, scene.World.Tuning.Robot.MaxHealth)
	assert.Equal(t, robotLook{Wreck: true, Half: robotWreckHalfSize}, robotLookOf(scene.World, robot.Entity))
}
