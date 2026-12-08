package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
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

// targetColor is the color of the name of what the player is working at, and of the line that
// joins it to them.
var targetColor = rendering.Color{R: 1, G: 0.9, B: 0.5, A: 0.85}

// drawTarget names what the player would work at, over it, and draws a line to it from the
// player, so that where a rover, its crate, and the switch of its door are all within reach it is
// clear which the menu is for. It is drawn while the key is waiting to be pressed, and the menu
// that it opens names its thing as well (interactionMenuRenderSystem).
func drawTarget(s *client.GameContext, from math.Vector, target world.Interactable) {
	name := world.NameOf(s.World, target)
	if name == "" {
		return
	}

	s.SpriteBatch.DrawLine(from, target.Position, 1.5, targetColor)

	width := s.Font.Width(name, targetLabelScale)
	s.SpriteBatch.DrawText(s.Font, target.Position.X-width/2, target.Position.Y-6, name,
		rendering.WithTextScale(targetLabelScale), rendering.WithTextColor(targetColor))
}

// targetLabelScale is the size of the name of what is being worked at.
const targetLabelScale = float32(0.3)

func (s *interactionRenderSystem) Process(elapsedMs int64) {
	// What is in the player's reach is what the last update found (client.Reach), and not
	// looked for again on every frame
	if s.InteractionMenu.Open() || !s.Reach.Found {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		s.SpriteBatch.Begin()
		drawTarget(s.GameContext, physicsComponent.Body.Position, s.Reach.Target)

		if !s.Reach.Offers {
			s.SpriteBatch.End()
			continue
		}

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
