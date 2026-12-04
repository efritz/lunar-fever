package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// npcOverlayRenderSystem marks each living npc in view with two things, in one pass over the
// npcs: a small bar over it, as full as the npc is healthy, and a badge for its behavior, a
// square of the behavior's color with its letter on it. The health of the player is drawn by
// the heads-up display instead.
type npcOverlayRenderSystem struct {
	*client.GameContext

	// letters holds the letters of the frame being drawn. It is kept between frames so that
	// drawing them allocates nothing.
	letters []behaviorBadgeLetter
}

// behaviorBadgeLetter is a letter to draw with the left end of its baseline at (x, y).
type behaviorBadgeLetter struct {
	x, y float32
	text string
}

func NewNpcOverlayRenderSystem(ctx *client.GameContext) system.System {
	return &npcOverlayRenderSystem{GameContext: ctx}
}

func (s *npcOverlayRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()
	s.letters = s.letters[:0]

	s.SpriteBatch.Begin()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		if s.Fallen(entity) {
			continue
		}

		position := physicsComponent.Body.Position

		if healthComponent, ok := s.HealthComponentManager.GetComponent(entity); ok {
			fraction := healthFraction(healthComponent)
			whole, left := npcHealthBar(position, fraction)

			if view.Intersects(whole) {
				fillRect(s.SpriteBatch, whole, healthBarBacking)
				fillRect(s.SpriteBatch, left, healthColor(fraction))
			}
		}

		if pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity); ok {
			x, y := behaviorBadgePosition(position)
			badge := math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + behaviorBadgeSize, Y: y + behaviorBadgeSize}}

			if view.Intersects(badge) {
				s.SpriteBatch.FillRect(x, y, behaviorBadgeSize, behaviorBadgeSize, behaviorColor(pathfindingComponent.Behavior))
				s.letters = append(s.letters, behaviorBadgeLetter{
					x:    x + 3,
					y:    y + behaviorBadgeSize - 3,
					text: pathfindingComponent.Behavior.Letter(),
				})
			}
		}
	}

	// Every square is drawn and then every letter, so that no letter is covered by the square
	// of an npc beside it.
	for _, l := range s.letters {
		s.SpriteBatch.DrawText(s.Font, l.x, l.y, l.text, rendering.WithTextScale(0.24))
	}

	s.SpriteBatch.End()
}
