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

// addRover adds a rover to a scene, facing up as it is made, and returns its body.
func addRover(t *testing.T, scene *worldtest.Scene, position math.Vector) *physics.Body {
	t.Helper()

	component, ok := scene.World.PhysicsComponentManager.GetComponent(world.CreateRover(scene.World, position))
	require.True(t, ok)

	return component.Body
}

func healthOf(t *testing.T, scene *worldtest.Scene, actor *worldtest.Actor) float32 {
	t.Helper()

	component, ok := scene.World.HealthComponentManager.GetComponent(actor.Entity)
	require.True(t, ok)

	return component.Health
}

// drive steers the rover up or down the room for a length of time, as the game drives it.
func drive(scene *deathScene, rover *physics.Body, direction math.Vector, ms int64) {
	scene.Run(ms, func() {
		walking.SteerBody(rover, direction, constants.StepMs)
	})
}

func TestRoverDrivenIntoAnNpcHurtsItOnce(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.AddNpc(worldtest.V(400, 300))
	rover := addRover(t, scene.Scene, worldtest.V(400, 600))

	damage := 0
	scene.World.EntityDamaged.Subscribe(func(world.EntityDamagedEvent) { damage++ })

	// The rover is driven up the room into the npc standing in its way, and goes on pushing
	// it up against the wall
	drive(scene, rover, worldtest.V(0, -1), 5000)

	assert.Equal(t, 1, damage, "one collision is one blow")
	assert.InDelta(t, 67, healthOf(t, scene.Scene, actor), 3, "a rover flat out takes about a third")
	assert.Less(t, actor.Body().Position.Y, float32(200), "the npc was pushed along")
	assert.Empty(t, scene.deaths.deaths)
}

func TestRoverThatRunsAnNpcDownAgainAndAgainKillsIt(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.AddNpc(worldtest.V(400, 300))
	rover := addRover(t, scene.Scene, worldtest.V(400, 600))

	// The rover backs off and comes again. Three blows at its full speed are enough.
	for range 3 {
		require.Empty(t, scene.deaths.deaths)
		drive(scene, rover, worldtest.V(0, -1), 3000)
		drive(scene, rover, worldtest.V(0, 1), 1500)
	}

	assert.Equal(t, constants.BodyFallenScientist, actor.Body().Name)
	assert.Len(t, scene.deaths.deaths, 1)

	// The body on the floor is run over without anything more coming of it
	left := healthOf(t, scene.Scene, actor)
	drive(scene, rover, worldtest.V(0, -1), 3000)
	assert.Equal(t, left, healthOf(t, scene.Scene, actor))
	assert.Len(t, scene.deaths.deaths, 1)
}

func TestScientistThatWalksIntoAParkedRoverIsNotHurt(t *testing.T) {
	scene := newDeathScene(t)
	rover := addRover(t, scene.Scene, worldtest.V(400, 500))
	parked := rover.Position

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
	assert.Less(t, rover.Position.Sub(parked).Len(), float32(constants.TileSize), "the rover was hardly moved")

	// The same scientist, standing in the way of the rover when it is driven, is hurt
	drive(scene, rover, worldtest.V(0, 1), 1000)
	drive(scene, rover, worldtest.V(0, -1), 3000)
	assert.Less(t, health.Health, float32(100))
}
