package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
)

type physicsRenderSystem struct {
	*GameContext
	emptyTexture rendering.Texture
}

func NewPhysicsRenderSystem(ctx *GameContext) system.System {
	return &physicsRenderSystem{GameContext: ctx}
}

func (s *physicsRenderSystem) Init() {
	s.emptyTexture = s.TextureLoader.Load("base").Region(7*32, 1*32, 32, 32)
}

func (s *physicsRenderSystem) Exit() {}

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

		x01, y01, x02, y02 := component.Body.CoverBound()
		w := x02 - x01
		h := y02 - y01

		s.SpriteBatch.Draw(s.emptyTexture, x01, y01, w, h, rendering.WithColor(rendering.Color{1, 0, 1, .35}))

		// Outline the actual collision shape of each fixture
		for _, fixture := range component.Body.Fixtures {
			for i := range fixture.Vertices {
				from := fixture.VertexInWorldSpace(component.Body, i)
				to := fixture.VertexInWorldSpace(component.Body, (i+1)%len(fixture.Vertices))
				edge := to.Sub(from)

				s.SpriteBatch.Draw(
					s.emptyTexture,
					from.X, from.Y-1, edge.Len(), 2,
					rendering.WithRotation(math.Atan232(edge.Y, edge.X)),
					rendering.WithOrigin(0, 1),
					rendering.WithColor(rendering.Color{1, 1, 0, 1}),
				)
			}
		}
	}

	s.SpriteBatch.End()
}
