package systems_test

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roverScene is a world over a map with no floor, and so no walls, with the player at the
// wheel of a rover in the middle of it.
type roverScene struct {
	*worldtest.Scene
	rover  *world.RoverComponent
	body   *physics.Body
	driver *physics.PhysicsComponent
}

func newRoverScene(t *testing.T) *roverScene {
	t.Helper()

	scene := worldtest.NewScene(maps.NewTileMap(40, 40))
	player := world.CreatePlayer(scene.World, worldtest.V(1000, 1300))
	rover := world.CreateRover(scene.World, worldtest.V(1280, 1280))
	require.True(t, world.EnterRover(scene.World, player, rover))

	roverComponent, ok := scene.World.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics, ok := scene.World.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	playerPhysics, ok := scene.World.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	return &roverScene{Scene: scene, rover: roverComponent, body: roverPhysics.Body, driver: playerPhysics}
}

func TestRoverIsFasterThanWalkingAndRollsToAStop(t *testing.T) {
	scene := newRoverScene(t)

	scene.rover.Throttle = 1
	scene.Run(5000)

	// The damping of the physics system holds it to a third of what it is steered toward
	speed := scene.body.LinearVelocity.Len()
	assert.InDelta(t, scene.World.Tuning.Rover.Speed/3, speed, 0.01)
	assert.Greater(t, speed, 1.3*constants.WalkSpeed*2/3, "a walking scientist settles at two thirds of the walking speed")
	assert.Less(t, scene.body.Position.Y, float32(1280-1000), "it went up the screen")
	assert.InDelta(t, 1280, scene.body.Position.X, 1e-2)
	assert.Equal(t, scene.body.Position, scene.driver.Body.Position, "and took its driver")

	scene.rover.Throttle = 0
	scene.Run(400)
	assert.Greater(t, scene.body.LinearVelocity.Len(), float32(world.StandingSpeed), "it coasts")
	scene.Run(3000)
	assert.Less(t, scene.body.LinearVelocity.Len(), float32(world.StandingSpeed))
}

func TestRoverTurnsAroundInTheWidthOfTheHangar(t *testing.T) {
	scene := newRoverScene(t)

	// Half a turn at full throttle with the tires all the way over
	scene.rover.Throttle, scene.rover.Steer = 1, 1
	west, east := scene.body.Position.X, scene.body.Position.X
	for scene.body.Orient < stdmath.Pi {
		scene.Run(constants.StepMs)
		west, east = min(west, scene.body.Position.X), max(east, scene.body.Position.X)
	}

	// The surface of the default map is nine tiles deep
	assert.Less(t, east-west, float32(5*constants.TileSize))
	assert.Greater(t, east-west, float32(3*constants.TileSize), "it slides wide of the circle its tires are turned to")
}
