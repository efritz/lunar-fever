package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// SporeCooldownMs is how long a launch of a spore keeps the next from being made: the world
// counts it, whoever launched.
const SporeCooldownMs = int64(1500)

// CanLaunch returns true if a scientist could launch a spore now: they are infected, up, not
// at the wheel of a rover, and no launch is still being waited out (SporeCooldown).
func CanLaunch(ctx *World, scientist entity.Entity) bool {
	if ctx.sporeCooldownMs > 0 || !ctx.Infected(scientist) || ctx.Fallen(scientist) {
		return false
	}

	_, driving := Driving(ctx, scientist)
	return !driving
}

// SporeCooldown returns how much of the wait for the next launch is left, in milliseconds,
// which is zero when a spore may be launched.
func SporeCooldown(ctx *World) int64 { return ctx.sporeCooldownMs }

// Launch sends a spore from the front of the body of a scientist, the way they face, and
// starts the cooldown. The spore flies, and where it ends it puffs into poison
// (`motes.Motes.Launch`). It returns false, and does nothing, if the scientist could not
// launch one (CanLaunch).
func Launch(ctx *World, scientist entity.Entity) bool {
	if !CanLaunch(ctx, scientist) {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}
	body := physicsComponent.Body

	// A body faces up the screen at no rotation.
	ctx.Motes.Launch(body.Position, body.Rotation.Mul(math.Vector{Y: -1}))
	ctx.sporeCooldownMs = SporeCooldownMs

	return true
}
