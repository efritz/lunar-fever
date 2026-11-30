package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type interactionSystem struct {
	*client.GameContext
}

func NewInteractionSystem(ctx *client.GameContext) system.System {
	return &interactionSystem{GameContext: ctx}
}

var interactionCooldown = 0.5

func (s *interactionSystem) Process(elapsedMs int64) {
	for _, entity := range s.PlayerCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		interactionComponent, ok := s.InteractionComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		healthComponent, ok := s.HealthComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		interactionComponent.CooldownTimer -= elapsedMs

		if s.Keyboard.IsKeyNewlyDown(glfw.KeyE) && world.CanInteract(physicsComponent, interactionComponent, healthComponent) {
			// TODO - should interact _against_ another object
			interactionComponent.Interacting = true
			interactionComponent.CooldownTimer = int64(interactionCooldown * 1000)
		} else {
			interactionComponent.Interacting = false
		}
	}
}
