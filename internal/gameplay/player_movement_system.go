package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/go-gl/glfw/v3.2/glfw"
)

type playerMovementSystem struct {
	*GameContext
}

func NewPlayerMovementSystem(ctx *GameContext) system.System {
	return &playerMovementSystem{GameContext: ctx}
}

func (s *playerMovementSystem) Process(elapsedMs int64) {
	if s.ControllingRover {
		return
	}

	playerXDir := float32(0)
	playerYDir := float32(0)
	if s.Keyboard.IsKeyDown(glfw.KeyS) {
		playerYDir++
	}
	if s.Keyboard.IsKeyDown(glfw.KeyW) {
		playerYDir--
	}
	if s.Keyboard.IsKeyDown(glfw.KeyD) {
		playerXDir++
	}
	if s.Keyboard.IsKeyDown(glfw.KeyA) {
		playerXDir--
	}

	if s.Keyboard.IsKeyDown(glfw.KeyLeftShift) {
		playerXDir *= 1.5
		playerYDir *= 1.5
	}

	mx := s.Camera.Unprojectx(float32(s.Mouse.X()))
	my := s.Camera.UnprojectY(float32(s.Mouse.Y()))

	for _, entity := range s.PlayerCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		if healthComponent, ok := s.HealthComponentManager.GetComponent(entity); !ok || healthComponent.Health <= 0 {
			physicsComponent.Body.LinearVelocity = math.Vector{0, 0}
			physicsComponent.Body.AngularVelocity = 0
			continue
		}

		angle := world.Facing(math.Vector{mx, my}.Sub(physicsComponent.Body.Position))

		if physicsComponent.Body.Orient != angle {
			physicsComponent.Body.SetOrient(angle)
		}

		if playerXDir != 0 || playerYDir != 0 {
			world.SteerBody(physicsComponent.Body, math.Vector{playerXDir, playerYDir}, elapsedMs)
		} else {
			world.BrakeBody(physicsComponent.Body, elapsedMs)
		}
	}
}
