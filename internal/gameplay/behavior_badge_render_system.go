package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
)

// behaviorBadgeRenderSystem marks each living npc with a badge for its behavior: a square of
// the behavior's color with its letter on it.
type behaviorBadgeRenderSystem struct {
	*GameContext
}

func NewBehaviorBadgeRenderSystem(ctx *GameContext) system.System {
	return &behaviorBadgeRenderSystem{GameContext: ctx}
}

func (s *behaviorBadgeRenderSystem) Process(elapsedMs int64) {
	// Text is drawn in screen space, so where each letter goes is projected through the camera
	view := s.Camera.Bounds()
	scale := constants.DisplayWidth / view.Width()

	type letter struct {
		x, y float32
		text string
	}
	var letters []letter

	s.SpriteBatch.Begin()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		if s.Fallen(entity) {
			continue
		}

		x, y := behaviorBadgePosition(physicsComponent.Body.Position)
		s.SpriteBatch.FillRect(x, y, behaviorBadgeSize, behaviorBadgeSize, behaviorColor(pathfindingComponent.Behavior))

		badge := math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + behaviorBadgeSize, Y: y + behaviorBadgeSize}}
		if !view.Intersects(badge) {
			continue
		}

		// Text is placed by the left end of its baseline
		letters = append(letters, letter{
			x:    (x + 3 - view.Min.X) * scale,
			y:    (y + behaviorBadgeSize - 3 - view.Min.Y) * scale,
			text: pathfindingComponent.Behavior.Letter(),
		})
	}

	s.SpriteBatch.End()

	for _, l := range letters {
		s.Font.Printf(l.x, l.y, l.text, rendering.WithTextScale(0.24*scale), rendering.WithTextColor(rendering.Black))
	}
}
