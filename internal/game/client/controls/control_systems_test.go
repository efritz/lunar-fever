package controls

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlayerMovementSystem(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity, "no keys")

	clienttest.Press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Y, float32(0), "up the screen")
	assert.Zero(t, physics.Body.LinearVelocity.X)

	walking := physics.Body.LinearVelocity.Len()
	clienttest.Press(ctx, glfw.KeyLeftShift)
	s.Process(8)
	assert.Greater(t, physics.Body.LinearVelocity.Len(), 2*walking*0.9, "running gains speed faster")

	clienttest.Release(ctx, glfw.KeyW)
	clienttest.Release(ctx, glfw.KeyLeftShift)
	moving := physics.Body.LinearVelocity.Len()
	s.Process(8)
	assert.Less(t, physics.Body.LinearVelocity.Len(), moving, "brakes with the keys released")
}

func TestPlayerFacesTheMouse(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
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
	ctx, player := clienttest.GameContext(t)
	s := NewPlayerMovementSystem(ctx)

	physics, _ := ctx.PhysicsComponentManager.GetComponent(player)
	physics.Body.LinearVelocity = math.Vector{X: 0.2}
	physics.Body.AngularVelocity = 1

	health, _ := ctx.HealthComponentManager.GetComponent(player)
	health.Health = 0

	clienttest.Press(ctx, glfw.KeyW)
	s.Process(8)
	assert.Equal(t, math.Vector{}, physics.Body.LinearVelocity)
	assert.Zero(t, physics.Body.AngularVelocity)
}

func TestRoverTakesOverTheMovementKeys(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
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
	clienttest.Press(ctx, glfw.KeyW)
	process()
	assert.NotZero(t, playerPhysics.Body.LinearVelocity.Len())
	assert.Zero(t, roverPhysics.Body.LinearVelocity.Len())
	assert.False(t, ctx.ControllingRover)

	// The rover is driven with the same keys once the player takes control of it
	clienttest.Press(ctx, glfw.KeyR)
	roverSystem.Process(8)
	require.True(t, ctx.ControllingRover)
	assert.Less(t, roverPhysics.Body.LinearVelocity.Y, float32(0), "forward is up the screen for a rover facing up")

	playerPhysics.Body.LinearVelocity = math.Vector{}
	ctx.Keyboard.Update()
	process()
	assert.Zero(t, playerPhysics.Body.LinearVelocity.Len(), "the player stands still while driving")

	// Holding the key does not hand control back and forth
	assert.True(t, ctx.ControllingRover)

	clienttest.Release(ctx, glfw.KeyR)
	clienttest.Press(ctx, glfw.KeyR)
	roverSystem.Process(8)
	assert.False(t, ctx.ControllingRover)
}

func TestRoverTiresTurnAndStraighten(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})
	s := NewRoverMovementSystem(ctx)

	clienttest.Press(ctx, glfw.KeyR)
	s.Process(8)
	ctx.Keyboard.Update()

	clienttest.Press(ctx, glfw.KeyD)
	for range 200 {
		s.Process(8)
	}
	assert.InDelta(t, stdmath.Pi/6, ctx.TireRotation, 1e-5, "the tires turn no further than this")

	clienttest.Release(ctx, glfw.KeyD)
	s.Process(8)
	assert.Less(t, ctx.TireRotation, float32(stdmath.Pi/6), "they straighten once the key is released")
}

func TestNpcCommandSystemSendsNpcsToTheClick(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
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
	ctx, _ := clienttest.GameContext(t)
	s := NewCameraMovementSystem(ctx)

	x1, y1 := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	s.Process(8)
	x, y := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	assert.Equal(t, [2]float32{x1, y1}, [2]float32{x, y}, "no keys")

	clienttest.Press(ctx, glfw.KeyRight)
	s.Process(8)
	x, y = ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	assert.NotEqual(t, x1, x, "the view moves sideways")
	assert.Equal(t, y1, y)
}

// The rover turns by the time it is told, so that it steers the same however long an
// update is: the game is updated as fast as the machine allows.
func TestRoverTurnsTheSameAtAnyUpdateRate(t *testing.T) {
	turned := func(elapsedMs int64, updates int) (orient, tires float32) {
		ctx, _ := clienttest.GameContext(t)
		rover := world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})
		s := NewRoverMovementSystem(ctx)

		clienttest.Press(ctx, glfw.KeyR)
		s.Process(elapsedMs)
		ctx.Keyboard.Update()

		clienttest.Press(ctx, glfw.KeyD)
		clienttest.Press(ctx, glfw.KeyW)
		for range updates {
			s.Process(elapsedMs)
		}

		roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		require.True(t, ok)
		return roverPhysics.Body.Orient, ctx.TireRotation
	}

	orient, tires := turned(8, 5)
	require.NotZero(t, orient)
	require.NotZero(t, tires)

	for _, elapsedMs := range []int64{1, 2, 4, 40} {
		gotOrient, gotTires := turned(elapsedMs, int(40/elapsedMs))
		assert.InDelta(t, orient, gotOrient, 1e-4, "updates of %dms", elapsedMs)
		assert.InDelta(t, tires, gotTires, 1e-4, "updates of %dms", elapsedMs)
	}

	_, tires = turned(0, 100)
	assert.Zero(t, tires, "an update of no time turns nothing")
}

func TestRoverTiresComeToRestStraight(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	world.CreateRover(ctx.World, math.Vector{X: 400, Y: 400})
	s := NewRoverMovementSystem(ctx)

	clienttest.Press(ctx, glfw.KeyR)
	s.Process(8)
	ctx.Keyboard.Update()

	ctx.TireRotation = stdmath.Pi / 6
	for range 100 {
		s.Process(3)
	}
	assert.Zero(t, ctx.TireRotation)

	s.Process(3)
	assert.Zero(t, ctx.TireRotation, "they do not turn back and forth about straight")
}
