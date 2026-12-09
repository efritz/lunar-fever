package controls

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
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
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)

	process := func() {
		playerSystem.Process(8)
		roverSystem.Process(8)
	}

	// On foot nothing is asked of the rover
	clienttest.Press(ctx, glfw.KeyW)
	process()
	assert.NotZero(t, playerPhysics.Body.LinearVelocity.Len())
	assert.Zero(t, roverComponent.Throttle)

	// The same keys drive the rover once the player is at its wheel
	require.True(t, world.EnterRover(ctx.World, player, rover))
	playerPhysics.Body.LinearVelocity = math.Vector{}
	clienttest.Press(ctx, glfw.KeyD)
	process()
	assert.Equal(t, float32(1), roverComponent.Throttle, "up the screen is ahead")
	assert.Equal(t, float32(1), roverComponent.Steer)
	assert.False(t, roverComponent.Brake)
	assert.Zero(t, playerPhysics.Body.LinearVelocity.Len(), "the keys do not walk a player who is driving")

	clienttest.Release(ctx, glfw.KeyW)
	clienttest.Release(ctx, glfw.KeyD)
	clienttest.Press(ctx, glfw.KeyS)
	clienttest.Press(ctx, glfw.KeyA)
	process()
	assert.Equal(t, float32(-1), roverComponent.Throttle)
	assert.Equal(t, float32(-1), roverComponent.Steer)

	// A driver who has the menu open is braked while they choose from it
	target, ok := world.InteractableFor(ctx.World, player)
	require.True(t, ok)
	ctx.InteractionMenu.Show(target, world.Choices(ctx.World, player, target))
	process()
	assert.True(t, roverComponent.Brake)

	// On foot again the keys are the player's
	ctx.InteractionMenu.Close()
	require.True(t, world.ExitRover(ctx.World, rover))
	process()
	assert.NotZero(t, playerPhysics.Body.LinearVelocity.Len())
}

func TestNpcCommandSystemSendsNpcsToTheClick(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	host := npc.Create(ctx.World, npc.Spawn{Position: math.Vector{X: 50, Y: 50}, Infected: true})
	human := npc.Create(ctx.World, npc.Spawn{Position: math.Vector{X: 90, Y: 50}})
	s := NewNpcCommandSystem(ctx)

	path, ok := ctx.PathfindingComponentManager.GetComponent(host)
	require.True(t, ok)
	humanPath, ok := ctx.PathfindingComponentManager.GetComponent(human)
	require.True(t, ok)

	ctx.Mouse.OnPositionChange(120, 80)
	ctx.Mouse.Update()
	s.Process(8)
	assert.Nil(t, path.Target, "nothing is clicked")

	// Without the cheats display the click is only a click
	ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	ctx.Mouse.Update()
	s.Process(8)
	assert.Nil(t, path.Target, "the cheats display is not up")
	ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)
	ctx.Mouse.Update()

	ctx.Debug.Show(client.DebugCheats)
	ctx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	ctx.Mouse.Update()
	s.Process(8)
	require.NotNil(t, path.Target)
	assert.Equal(t, ctx.Camera.Unproject(math.Vector{X: 120, Y: 80}), *path.Target)
	assert.Nil(t, humanPath.Target, "an npc that is not infected keeps to its routine, and is not ordered")

	// Holding the button does not send them again
	path.Target = nil
	ctx.Mouse.Update()
	s.Process(8)
	assert.Nil(t, path.Target)
}

func TestCameraMovementSystemOnlyZooms(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)
	s := NewCameraMovementSystem(ctx)

	x1, y1 := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	clienttest.Press(ctx, glfw.KeyRight)
	s.Process(8)
	x, y := ctx.Camera.Bounds().Min.X, ctx.Camera.Bounds().Min.Y
	assert.Equal(t, [2]float32{x1, y1}, [2]float32{x, y}, "the arrows do not pan the camera")
}

// The camera is on the player on every update, and eases to the body they move into before it
// follows that one.
func TestCameraFollowSystemKeepsTheCameraOnThePlayer(t *testing.T) {
	ctx, player := clienttest.GameContext(t)
	s := NewCameraFollowSystem(ctx)
	s.(interface{ Init() }).Init()

	body, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	body.Body.Position = math.Vector{X: 300, Y: 200}
	s.Process(8)
	assert.InDelta(t, 300, ctx.Camera.Bounds().Center().X, 1e-3)
	assert.InDelta(t, 200, ctx.Camera.Bounds().Center().Y, 1e-3)

	body.Body.Position = math.Vector{X: 340, Y: 260}
	s.Process(8)
	assert.Greater(t, ctx.Camera.Bounds().Center().X, float32(300), "it moves with them")
	assert.Less(t, ctx.Camera.Bounds().Center().X, float32(340), "and is a little behind them")

	for range 400 {
		s.Process(8)
	}
	assert.InDelta(t, 340, ctx.Camera.Bounds().Center().X, 1e-2, "and comes to them")
	assert.InDelta(t, 260, ctx.Camera.Bounds().Center().Y, 1e-2)
}
