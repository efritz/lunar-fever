package render

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// npcHealthRenderSystem draws a small bar over each living npc, as full as the npc is
// healthy. The health of the player is drawn by the heads-up display instead.
type npcHealthRenderSystem struct {
	*client.GameContext
}

func NewNpcHealthRenderSystem(ctx *client.GameContext) system.System {
	return &npcHealthRenderSystem{GameContext: ctx}
}

func (s *npcHealthRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()

	for _, entity := range s.NpcCollection.Entities() {
		healthComponent, ok := s.HealthComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		if s.Fallen(entity) {
			continue
		}

		fraction := healthFraction(healthComponent)
		whole, left := npcHealthBar(physicsComponent.Body.Position, fraction)
		if !view.Intersects(whole) {
			continue
		}

		fillRect(s.SpriteBatch, whole, healthBarBacking)
		fillRect(s.SpriteBatch, left, healthColor(fraction))
	}

	s.SpriteBatch.End()
}
