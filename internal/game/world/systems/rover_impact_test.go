package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// drivenRover is a rover in a scene with an npc at its wheel.
type drivenRover struct {
	body      *physics.Body
	component *world.RoverComponent
}

// addRover adds a rover to a scene, facing up as it is made, with a driver who asks nothing
// of it yet.
func addRover(t *testing.T, scene *worldtest.Scene, position math.Vector) *drivenRover {
	t.Helper()

	rover := world.CreateRover(scene.World, position)
	physicsComponent, ok := scene.World.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverComponent, ok := scene.World.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)

	driver := scene.AddNpc(position)
	require.True(t, world.EnterRover(scene.World, driver.Entity, rover))

	return &drivenRover{body: physicsComponent.Body, component: roverComponent}
}

func healthOf(t *testing.T, scene *worldtest.Scene, actor *worldtest.Actor) float32 {
	t.Helper()

	component, ok := scene.World.HealthComponentManager.GetComponent(actor.Entity)
	require.True(t, ok)

	return component.Health
}

// drive holds the throttle of the rover for a length of time: 1 is full ahead, which is up
// the room, and -1 full reverse.
func drive(scene *deathScene, rover *drivenRover, throttle float32, ms int64) {
	rover.component.Throttle = throttle
	scene.Run(ms)
	rover.component.Throttle = 0
}

func TestRoverDrivenIntoAnNpcHurtsItOnce(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.AddNpc(worldtest.V(400, 250))
	rover := addRover(t, scene.Scene, worldtest.V(400, 650))

	damage := 0
	scene.World.EntityDamaged.Subscribe(func(world.EntityDamagedEvent) { damage++ })

	// The rover is driven up the room into the npc standing in its way, and goes on pushing
	// it up against the wall
	drive(scene, rover, 1, 5000)

	assert.Equal(t, 1, damage, "one collision is one blow")
	assert.Less(t, healthOf(t, scene.Scene, actor), float32(95))
	assert.Greater(t, healthOf(t, scene.Scene, actor), float32(50), "the rover had no room to get to its full speed")
	assert.Less(t, actor.Body().Position.Y, float32(200), "the npc was pushed along")
	assert.Empty(t, scene.deaths.deaths)
}

func TestRoverThatRunsAnNpcDownAgainAndAgainKillsIt(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.AddNpc(worldtest.V(400, 250))
	rover := addRover(t, scene.Scene, worldtest.V(400, 650))

	damage := 0
	scene.World.EntityDamaged.Subscribe(func(world.EntityDamagedEvent) { damage++ })

	// The rover backs off and comes again, and each time it does is one more blow
	rounds := 0
	for ; rounds < 30 && len(scene.deaths.deaths) == 0; rounds++ {
		drive(scene, rover, 1, 3000)
		drive(scene, rover, -1, 3000)
		require.Equal(t, rounds+1, damage)
	}

	assert.Greater(t, rounds, 1, "one blow does not kill")
	assert.Equal(t, constants.BodyFallenScientist, actor.Body().Name)
	assert.Len(t, scene.deaths.deaths, 1)

	// The body on the floor is run into without anything more coming of it
	left := healthOf(t, scene.Scene, actor)
	drive(scene, rover, 1, 3000)
	assert.Equal(t, left, healthOf(t, scene.Scene, actor))
	assert.Len(t, scene.deaths.deaths, 1)
}

func TestScientistThatWalksIntoAParkedRoverIsNotHurt(t *testing.T) {
	scene := newDeathScene(t)
	rover := addRover(t, scene.Scene, worldtest.V(400, 550))
	parked := rover.body.Position

	// The player is a scientist that nothing steers but the test
	player := world.CreatePlayer(scene.World, worldtest.V(400, 300))
	component, ok := scene.World.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	health, ok := scene.World.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	touched := false
	scene.World.EntitiesCollided.Subscribe(func(physics.EntitiesCollidedEvent) { touched = true })

	// It is walked straight down into the rover, and goes on pushing at it
	scene.Run(3000, func() {
		walking.SteerBody(component.Body, worldtest.V(0, 1), constants.StepMs)
	})

	require.True(t, touched, "the scientist reached the rover")
	assert.Equal(t, float32(100), health.Health)
	assert.Less(t, rover.body.Position.Sub(parked).Len(), float32(constants.TileSize), "the rover was hardly moved")

	// The same scientist, in the way of the rover when it is driven, is hurt, and the
	// driver, who is carried inside it, is not
	drive(scene, rover, -1, 1500)
	drive(scene, rover, 1, 3000)
	assert.Less(t, health.Health, float32(100))

	driver, ok := scene.World.HealthComponentManager.GetComponent(rover.component.Driver)
	require.True(t, ok)
	assert.Equal(t, float32(100), driver.Health)
}
