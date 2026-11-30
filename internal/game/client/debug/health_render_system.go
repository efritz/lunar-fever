package debug

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// healthBarWidth and healthBarHeight are the size of a health bar, and healthBarGap how
	// far above the body it floats.
	healthBarWidth  = float32(40)
	healthBarHeight = float32(5)
	healthBarGap    = float32(6)
)

// healthRenderSystem is part of the debug overlay: it draws a bar over every body that has
// health, as full as the body is healthy.
type healthRenderSystem struct {
	*client.GameContext
}

func NewHealthRenderSystem(ctx *client.GameContext) system.System {
	return &healthRenderSystem{GameContext: ctx}
}

func (s *healthRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugHealth) {
		return
	}

	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()

	for _, entity := range s.PhysicsCollection.Entities() {
		healthComponent, ok := s.HealthComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		whole, left := healthBar(physicsComponent.Body.CoverBound(), healthComponent.Health, healthComponent.MaxHealth)
		if !view.Intersects(whole) {
			continue
		}

		fillBounds(s.SpriteBatch, whole, rendering.Color{R: 0, G: 0, B: 0, A: 0.6})
		fillBounds(s.SpriteBatch, left, rendering.Color{R: 0.2, G: 0.9, B: 0.3, A: 1})
	}

	s.SpriteBatch.End()
}

// healthBar returns the whole of the bar over a body with the given bounds, and the part of
// it, from the left, that stands for the health the body has left.
func healthBar(bounds math.Rect, health, maxHealth float32) (whole, left math.Rect) {
	corner := math.Vector{X: bounds.Center().X - healthBarWidth/2, Y: bounds.Min.Y - healthBarGap - healthBarHeight}
	whole = math.Rect{Min: corner, Max: math.Vector{X: corner.X + healthBarWidth, Y: corner.Y + healthBarHeight}}

	fraction := float32(0)
	if maxHealth > 0 {
		fraction = max(0, min(1, health/maxHealth))
	}

	left = whole
	left.Max.X = whole.Min.X + healthBarWidth*fraction

	return whole, left
}
