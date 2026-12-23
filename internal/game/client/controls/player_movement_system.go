package controls

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type playerMovementSystem struct {
	*client.GameContext
}

func NewPlayerMovementSystem(ctx *client.GameContext) system.System {
	return &playerMovementSystem{GameContext: ctx}
}

func (s *playerMovementSystem) Process(elapsedMs int64) {
	playerXDir := float32(s.Keyboard.Axis(glfw.KeyA, glfw.KeyD))
	playerYDir := float32(s.Keyboard.Axis(glfw.KeyW, glfw.KeyS))

	if s.Keyboard.IsKeyDown(glfw.KeyLeftShift) {
		playerXDir *= 1.5
		playerYDir *= 1.5
	}

	// A player with the interaction menu open stands where they are and faces what they are
	// working at. The mouse is choosing from the menu, and the keys would walk them away.
	facing := s.Camera.Unproject(s.Mouse.Position())
	if s.InteractionMenu.Open() {
		facing = s.InteractionMenu.Target.Position
		playerXDir, playerYDir = 0, 0
	}

	// A scene that takes the walking keys (a cutscene) has the player brake where they stand,
	// facing the way they were: the mouse is not theirs either.
	walks := s.SceneAllows(world.SceneInputWalk)
	if !walks {
		playerXDir, playerYDir = 0, 0
	}

	for _, entity := range s.PlayerCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		// A player in the rover goes where it does, and the keys drive it
		if _, driving := world.Driving(s.World, entity); driving {
			continue
		}

		if healthComponent, ok := s.HealthComponentManager.GetComponent(entity); !ok || !healthComponent.Alive() {
			// A burst of air carries a body off, which is braked against it where it would
			// otherwise lie still.
			if s.Swept(physicsComponent.Body.Position) {
				walking.BrakeBody(physicsComponent.Body, elapsedMs)
			} else {
				physicsComponent.Body.LinearVelocity = math.Vector{0, 0}
				physicsComponent.Body.AngularVelocity = 0
			}
			continue
		}

		angle := walking.Facing(facing.Sub(physicsComponent.Body.Position))

		if walks && physicsComponent.Body.Orient != angle {
			physicsComponent.Body.SetOrient(angle)
		}

		if playerXDir != 0 || playerYDir != 0 {
			walking.SteerBody(physicsComponent.Body, math.Vector{playerXDir, playerYDir}, elapsedMs)
		} else {
			walking.BrakeBody(physicsComponent.Body, elapsedMs)
		}
	}
}
