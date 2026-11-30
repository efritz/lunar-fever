package world

import "github.com/efritz/lunar-fever/internal/engine/core/physics"

// StandingSpeed is the speed below which a body counts as standing where it is. A scientist
// has to be standing to start working at something, and is drawn standing below it.
const StandingSpeed = 0.05

type InteractionComponent struct {
	Interacting   bool
	CooldownTimer int64
}

type InteractionComponentType struct{}

var interactionComponentType = InteractionComponentType{}

func (c *InteractionComponent) ComponentType() InteractionComponentType {
	return interactionComponentType
}

// CanInteract returns true if a scientist is free to start working at something: alive,
// standing, and not still getting over the last time.
func CanInteract(physicsComponent *physics.PhysicsComponent, interactionComponent *InteractionComponent, healthComponent *HealthComponent) bool {
	if !healthComponent.Alive() {
		return false
	}

	if physicsComponent.Body.LinearVelocity.Len() >= StandingSpeed {
		return false
	}

	if interactionComponent.CooldownTimer > 0 {
		return false
	}

	return true
}
