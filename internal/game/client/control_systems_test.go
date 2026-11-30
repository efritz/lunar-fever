package client

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlayerMovementSystem(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity, "no keys")

	press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Y, float32(0), "up the screen")
	assert.Zero(t, physics.Body.LinearVelocity.X)

	walking := physics.Body.LinearVelocity.Len()
	press(ctx, glfw.KeyLeftShift)
	s.Process(8)
	assert.Greater(t, physics.Body.LinearVelocity.Len(), 2*walking*0.9, "running gains speed faster")

	release(ctx, glfw.KeyW)
	release(ctx, glfw.KeyLeftShift)
	moving := physics.Body.LinearVelocity.Len()
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Len(), moving, "brakes with the keys released")
}

func TestPlayerFacesTheMouse(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, _ := ctx.PhysicsComponentManager.GetComponent(player)
	position := physics.Body.Position

	// Sprites face up at zero rotation, so a mouse to the right is a quarter turn
	ctx.Mouse.OnPositionChange(float64(position.X+100), float64(position.Y))
	ctx.Mouse.Update()
	s.Process(8)
	assert.InDelta(t, stdmath.Pi/2, physics.Body.Orient, 1e-5)

	ctx.Mouse.OnPositionChange(float64(position.X), float64(position.Y+100))
	ctx.Mouse.Update()
	s.Process(8)
	assert.InDelta(t, stdmath.Pi, physics.Body.Orient, 1e-5)
}

func TestDeadPlayerDoesNotMove(t *testing.T) {
	ctx, player := testGameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physics.Body.LinearVelocity = math.Vector{X: 0.2}
	physics.Body.AngularVelocity = 1

	health, _ := ctx.HealthComponentManager.GetComponent(player)
	health.Health = 0

	press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity)
	assert.Zero(t, physics.Body.AngularVelocity)
}

func TestRoverTakesOverTheMovementKeys(t *testing.T) {
	ctx, player := testGameContext(t)
	rover := world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})

	playerSystem := NewPlayerMovementSystem(ctx)
	roverSystem := NewRoverMovementSystem(ctx)

	playerPhysics, _ := ctx.PhysicsComponentManager.GetComponent(player)
	roverPhysics, _ := ctx.PhysicsComponentManager.GetComponent(rover)

	process := func() {
		playerSystem.Process(8)
		roverSystem.Process(8)
	}

	// On foot the rover stays where it is
	press(ctx, glfw.KeyW)
	process()
	assert.NotZero(t, playerPhysics.Body.LinearVelocity.Len())
	assert.Zero(t, roverPhysics.Body.LinearVelocity.Len())
	assert.False(t, ctx.ControllingRover)

	// The rover is driven with the same keys once the player takes control of it
	press(ctx, glfw.KeyR)
	roverSystem.Process(8)
	require.True(t, ctx.ControllingRover)
	assert.Less(t, roverPhysics.Body.LinearVelocity.Y, float32(0), "forward is up the screen for a rover facing up")

	playerPhysics.Body.LinearVelocity = math.Vector{}
	ctx.Keyboard.Update()
	process()
	assert.Zero(t, playerPhysics.Body.LinearVelocity.Len(), "the player stands still while driving")

	// Holding the key does not hand control back and forth
	assert.True(t, ctx.ControllingRover)

	release(ctx, glfw.KeyR)
	press(ctx, glfw.KeyR)
	roverSystem.Process(8)
	assert.False(t, ctx.ControllingRover)
}

func TestRoverTiresTurnAndStraighten(t *testing.T) {
	ctx, _ := testGameContext(t)
	world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})
	s := NewRoverMovementSystem(ctx)

	press(ctx, glfw.KeyR)
	s.Process(8)
	ctx.Keyboard.Update()

	press(ctx, glfw.KeyD)
	for range 200 {
		s.Process(8)
	}
	assert.InDelta(t, stdmath.Pi/6, ctx.TireRotation, 1e-5, "the tires turn no further than this")

	release(ctx, glfw.KeyD)
	s.Process(8)
	assert.Less(t, ctx.TireRotation, float32(stdmath.Pi/6), "they straighten once the key is released")
}

// A new game starts on foot with the overlay off, whatever the last one was left doing.
func TestGameStateIsNotSharedBetweenGames(t *testing.T) {
	first, _ := testGameContext(t)
	first.Debug = true
	first.ControllingRover = true
	first.TireRotation = 0.3

	second, _ := testGameContext(t)
	assert.False(t, second.Debug)
	assert.False(t, second.ControllingRover)
	assert.Zero(t, second.TireRotation)
}

func TestNpcCommandSystemSendsNpcsToTheClick(t *testing.T) {
	ctx, _ := testGameContext(t)
	npc := npc.Create(ctx.World, npc.Spawn{Position: math.Vector{X: 50, Y: 50}})
	s := NewNpcCommandSystem(ctx)

	path, ok := ctx.PathfindingComponentManager.GetComponent(npc)
	require.True(t, ok)

	ctx.Mouse.OnPositionChange(120, 80)
	ctx.Mouse.Update()
	s.Process(8)
	assert.Nil(t, path.Target, "nothing is clicked")

	ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	ctx.Mouse.Update()
	s.Process(8)
	require.NotNil(t, path.Target)
	assert.Equal(t, ctx.Camera.Unproject(math.Vector{X: 120, Y: 80}), *path.Target)

	// Holding the button does not send them again
	path.Target = nil
	ctx.Mouse.Update()
	s.Process(8)
	assert.Nil(t, path.Target)
}

func TestCameraMovementSystem(t *testing.T) {
	ctx, _ := testGameContext(t)
	s := NewCameraMovementSystem(ctx)

	x1, y1 := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	s.Process(8)
	x, y := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	assert.Equal(t, [2]float32{x1, y1}, [2]float32{x, y}, "no keys")

	press(ctx, glfw.KeyRight)
	s.Process(8)
	x, y = ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	assert.NotEqual(t, x1, x, "the view moves sideways")
	assert.Equal(t, y1, y)
}
