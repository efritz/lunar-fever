package controls

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type roverMovementSystem struct {
	*client.GameContext
}

func NewRoverMovementSystem(ctx *client.GameContext) system.System {
	return &roverMovementSystem{GameContext: ctx}
}

// The rover turns by the time it is told and not by the update, so that it steers the same
// however fast the game is updated. The rates are what the turns were for an update of 8 ms.
const (
	// roverTurnRate is how fast the rover turns while it is driven and steered, in radians
	// per millisecond. Its tires turn twice as fast.
	roverTurnRate = stdmath.Pi / (128 + 64) / 8

	// tireStraightenRate is how fast the tires straighten once the rover is no longer
	// steered, in radians per millisecond.
	tireStraightenRate = stdmath.Pi / 128 / 8
)

func (s *roverMovementSystem) Process(elapsedMs int64) {
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyR) {
		s.ControllingRover = !s.ControllingRover
	}
	if !s.ControllingRover {
		return
	}

	roverXDir := int64(s.Keyboard.Axis(glfw.KeyA, glfw.KeyD))
	roverYDir := int64(s.Keyboard.Axis(glfw.KeyW, glfw.KeyS))

	for _, entity := range s.RoverCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		// angle := math.Atan232(my-component.Body.Position.Y, mx-component.Body.Position.X)
		// if angle < 0 {
		// 	angle = (2 * stdmath.Pi) - (-angle)
		// }
		//
		// 	component.Body.SetOrient(angle)

		if roverXDir != 0 {
			dx := roverTurnRate * float32(roverXDir) * float32(elapsedMs)
			s.TireRotation = math.Clamp(s.TireRotation+dx*2, -stdmath.Pi/6, stdmath.Pi/6)

			if roverYDir != 0 {
				component.Body.SetOrient(component.Body.Orient + dx*-float32(roverYDir))
			}
		} else {
			// The tires straighten, and stop at straight: a step past it would leave
			// them turning back and forth.
			straighten := tireStraightenRate * float32(elapsedMs)
			if s.TireRotation > 0 {
				s.TireRotation = max(0, s.TireRotation-straighten)
			} else {
				s.TireRotation = min(0, s.TireRotation+straighten)
			}
		}

		if roverYDir != 0 {
			walking.SteerBody(component.Body, component.Body.Rotation.Mul(math.Vector{0, float32(roverYDir)}), elapsedMs)
		} else {
			walking.BrakeBody(component.Body, elapsedMs)
		}
	}
}
