package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/game"
	"github.com/efritz/lunar-fever/internal/engine/physics"
)

// StepMs is the length of the fixed step the world is updated in, by the game and by the
// headless simulator alike.
const StepMs = game.TargetElapsedTimeMs

// AddSystems adds the systems that move bodies around the base to an update manager.
// The game and the headless simulator both build their update loop with it, so a system
// added here runs in both, in the same order.
//
// Bodies are moved and their collisions resolved first. The controllers, which are whatever
// decides where bodies go from outside the world (the keyboard and mouse in the game), run
// next, so that doors and npcs react in the same update to what they did.
func AddSystems(manager *system.Manager, ctx *World, controllers ...system.System) {
	manager.Add(physics.NewPhysicsComponentSystem(ctx.EventManager, ctx.ComponentManager, ctx.PhysicsCollection), 0)
	manager.Add(physics.NewCollisionResolution(ctx.EventManager, ctx.ComponentManager, ctx.PhysicsCollection), 0)
	manager.Add(NewHealthSystem(ctx), 0)

	for _, controller := range controllers {
		manager.Add(controller, 0)
	}

	manager.Add(NewDoorOpenerSystem(ctx), 0)
	manager.Add(NewNpcMovementSystem(ctx), 0)
}

// CreateMapBodies creates the bodies of everything that is part of the tile map itself.
func CreateMapBodies(ctx *World) {
	createWalls(ctx)
	createFixtures(ctx)
}

const (
	// walkSpeed is the speed in units per millisecond that a body walking in a direction of
	// unit length is steered toward. The physics system damps velocity, so it settles below it.
	walkSpeed = float32(0.35)

	// walkBlend and brakeBlend are the fractions of the way a body's velocity moves, per
	// second, toward its walking velocity and toward a standstill.
	walkBlend  = float32(4)
	brakeBlend = float32(8)

	// RestingSpeed is the speed below which a body has come to rest.
	RestingSpeed = float32(0.02)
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
		Add(direction.Muls(walkSpeed * dt * walkBlend))
}

// BrakeBody blends the velocity and spin of a body toward a standstill.
func BrakeBody(body *physics.Body, elapsedMs int64) {
	dt := float32(elapsedMs) / 1000

	body.LinearVelocity = body.LinearVelocity.Muls(1 - dt*brakeBlend)
	body.AngularVelocity *= 1 - dt*brakeBlend
}
