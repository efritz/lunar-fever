package client

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

type physicsRenderSystem struct {
	*GameContext
}

func NewPhysicsRenderSystem(ctx *GameContext) system.System {
	return &physicsRenderSystem{GameContext: ctx}
}

func (s *physicsRenderSystem) Process(elapsedMs int64) {
	if !s.Debug {
		return
	}

	s.SpriteBatch.Begin()

	for _, entity := range s.PhysicsCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || component.CollisionsDisabled {
			continue
		}

		bounds := component.Body.CoverBound()
		s.SpriteBatch.FillRect(bounds.Min.X, bounds.Min.Y, bounds.Width(), bounds.Height(), rendering.Color{1, 0, 1, .35})

		// Outline the actual collision shape of each fixture
		for _, fixture := range component.Body.Fixtures {
			for i := range fixture.Vertices {
				from := fixture.VertexInWorldSpace(component.Body, i)
				to := fixture.VertexInWorldSpace(component.Body, (i+1)%len(fixture.Vertices))
				edge := to.Sub(from)

				s.SpriteBatch.DrawLine(from.X, from.Y-1, edge, 2, rendering.Color{1, 1, 0, 1})
			}
		}
	}

	s.SpriteBatch.End()
}
