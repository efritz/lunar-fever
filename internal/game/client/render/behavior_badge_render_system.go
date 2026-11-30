package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// behaviorBadgeRenderSystem marks each living npc with a badge for its behavior: a square of
// the behavior's color with its letter on it.
type behaviorBadgeRenderSystem struct {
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

func NewBehaviorBadgeRenderSystem(ctx *client.GameContext) system.System {
	return &behaviorBadgeRenderSystem{GameContext: ctx}
}

func (s *behaviorBadgeRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()
	s.letters = s.letters[:0]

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
		badge := math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + behaviorBadgeSize, Y: y + behaviorBadgeSize}}
		if !view.Intersects(badge) {
			continue
		}

		s.SpriteBatch.FillRect(x, y, behaviorBadgeSize, behaviorBadgeSize, behaviorColor(pathfindingComponent.Behavior))
		s.letters = append(s.letters, behaviorBadgeLetter{
			x:    x + 3,
			y:    y + behaviorBadgeSize - 3,
			text: pathfindingComponent.Behavior.Letter(),
		})
	}

	// The squares and the letters are drawn from different textures, and the batch goes to
	// the graphics card whenever the texture changes. Drawing every square and then every
	// letter sends it twice a frame, where a letter after each square would send it twice
	// an npc.
	for _, l := range s.letters {
		s.SpriteBatch.DrawText(s.Font, l.x, l.y, l.text, rendering.WithTextScale(0.24))
	}

	s.SpriteBatch.End()
}
