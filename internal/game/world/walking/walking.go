// Package walking is how a body is walked: steered toward a walking velocity, braked to a
// standstill, and turned to face the way it is going. The player, scripted bodies, and npcs
// all move by these. It needs a body and nothing else of the world.
package walking

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

const (
	// walkBlend and brakeBlend are the fractions of the way a body's velocity moves, per
	// second, toward its walking velocity and toward a standstill.
	walkBlend  = float32(4)
	brakeBlend = float32(8)
)

// Facing returns the orientation of a body that faces along a direction. Sprites face up at
// zero rotation, so it is a quarter turn on from the angle of the direction.
func Facing(direction math.Vector) float32 {
	angle := math.Atan232(direction.Y, direction.X)
	if angle < 0 {
		angle = (2 * stdmath.Pi) - (-angle)
	}

	return angle + float32(stdmath.Pi/2)
}

// SteerBody blends the velocity of a body toward walking in the given direction. A direction
// longer than a unit makes for a proportionally faster walk.
func SteerBody(body *physics.Body, direction math.Vector, elapsedMs int64) {
	dt := float32(elapsedMs) / 1000

	body.LinearVelocity = body.LinearVelocity.
		Muls(1 - dt*walkBlend).
		Add(direction.Muls(constants.WalkSpeed * dt * walkBlend))
}

// BrakeBody blends the velocity and spin of a body toward a standstill.
func BrakeBody(body *physics.Body, elapsedMs int64) {
	dt := float32(elapsedMs) / 1000

	body.LinearVelocity = body.LinearVelocity.Muls(1 - dt*brakeBlend)
	body.AngularVelocity *= 1 - dt*brakeBlend
}
