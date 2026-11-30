package render

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// interactionRenderSystem draws the key that opens the interaction menu beside the player
// while there is something in their reach to open it on.
type interactionRenderSystem struct {
	*client.GameContext
}

func NewInteractionRenderSystem(ctx *client.GameContext) system.System {
	return &interactionRenderSystem{GameContext: ctx}
}

func (s *interactionRenderSystem) Process(elapsedMs int64) {
	if s.InteractionMenu.Open() {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		target, ok := world.InteractableFor(s.World, entity)
		if !ok || !offersSomething(world.Choices(s.World, entity, target)) {
			continue
		}

		s.SpriteBatch.Begin()

		corner := physicsComponent.Body.NonorientedBound().Min
		x1, y1 := corner.X, corner.Y
		w := float32(15)
		h := float32(15)

		// The prompt is drawn through the batch with the square it sits on, so both are
		// placed in the world and stay on the player as the camera moves.
		s.SpriteBatch.FillRect(x1, y1, w, h, rendering.White, rendering.WithOrigin(w/2, h/2))
		s.SpriteBatch.DrawText(s.Font, x1+4, y1+12, "e",
			rendering.WithTextScale(0.3),
			rendering.WithTextColor(rendering.Color{0, 0, 0, 0.5}),
		)
		s.SpriteBatch.End()
	}
}

// offersSomething returns true if any of the choices can be made. The rover offers its
// driver nothing until it has stopped where there is room to get out.
func offersSomething(choices []world.Choice) bool {
	for _, choice := range choices {
		if choice.Enabled {
			return true
		}
	}

	return false
}
