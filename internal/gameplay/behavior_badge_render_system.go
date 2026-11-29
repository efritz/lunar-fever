package gameplay

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
)

// behaviorBadgeRenderSystem marks each living npc with a badge for its behavior: a square of
// the behavior's color with its letter on it.
type behaviorBadgeRenderSystem struct {
	*GameContext
	emptyTexture rendering.Texture
}

func NewBehaviorBadgeRenderSystem(ctx *GameContext) system.System {
	return &behaviorBadgeRenderSystem{GameContext: ctx}
}

func (s *behaviorBadgeRenderSystem) Init() {
	s.emptyTexture = s.TextureLoader.White()
}

func (s *behaviorBadgeRenderSystem) Process(elapsedMs int64) {
	// Text is drawn in screen space, so where each letter goes is projected through the camera
	x1, y1, x2, y2 := s.Camera.Bounds()
	scale := constants.DisplayWidth / (x2 - x1)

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
		if healthComponent, ok := s.HealthComponentManager.GetComponent(entity); ok && healthComponent.Health <= 0 {
			continue
		}

		x, y := behaviorBadgePosition(physicsComponent.Body.Position)
		s.SpriteBatch.Draw(s.emptyTexture, x, y, behaviorBadgeSize, behaviorBadgeSize, rendering.WithColor(behaviorColor(pathfindingComponent.Behavior)))

		if x+behaviorBadgeSize < x1 || x > x2 || y+behaviorBadgeSize < y1 || y > y2 {
			continue
		}

		// Text is placed by the left end of its baseline
		letters = append(letters, letter{
			x:    (x + 3 - x1) * scale,
			y:    (y + behaviorBadgeSize - 3 - y1) * scale,
			text: pathfindingComponent.Behavior.Letter(),
		})
	}

	s.SpriteBatch.End()

	for _, l := range letters {
		s.Font.Printf(l.x, l.y, l.text, rendering.WithTextScale(0.24*scale), rendering.WithTextColor(rendering.Black))
	}
}
