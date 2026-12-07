package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/system"

// InteractionCooldownSystem counts the cooldown of every scientist that can work at things down,
// and clears Interacting, which lasts the one update after Interact sets it. It runs before
// whatever calls Interact, so that a reach is seen by everything after it in the update that
// makes it.
type InteractionCooldownSystem struct {
	*World
}

func NewInteractionCooldownSystem(ctx *World) system.System {
	return &InteractionCooldownSystem{World: ctx}
}

func (s *InteractionCooldownSystem) Process(elapsedMs int64) {
	for _, scientist := range s.ScientistCollection.Entities() {
		interactionComponent, ok := s.InteractionComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		interactionComponent.CooldownTimer -= elapsedMs
		interactionComponent.Interacting = false
	}

	s.endReadingOutOfReach()
}
