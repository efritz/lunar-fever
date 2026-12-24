package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// roverMovementSystem hands the movement keys to the rover while the player is at its
// wheel. It only says what is asked of the rover: how that drives it is the world's
// (world.RoverComponent).
type roverMovementSystem struct {
	*client.GameContext
}

func NewRoverMovementSystem(ctx *client.GameContext) system.System {
	return &roverMovementSystem{GameContext: ctx}
}

func (s *roverMovementSystem) Process(elapsedMs int64) {
	for _, player := range s.PlayerCollection.Entities() {
		rover, ok := world.Driving(s.World, player)
		if !ok {
			continue
		}

		roverComponent, ok := s.RoverComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		// Up the screen is ahead for the keys, and so is the negative of their axis
		roverComponent.Throttle = -float32(s.Keyboard.Axis(glfw.KeyW, glfw.KeyS))
		roverComponent.Steer = float32(s.Keyboard.Axis(glfw.KeyA, glfw.KeyD))

		// A driver with the interaction menu open is choosing from it, and has to have
		// stopped to get out. A scene that takes the walking keys stops the rover too.
		roverComponent.Brake = s.InteractionMenu.Open()
		if !s.SceneAllows(world.SceneInputWalk) {
			roverComponent.Throttle, roverComponent.Steer, roverComponent.Brake = 0, 0, true
		}
	}
}
