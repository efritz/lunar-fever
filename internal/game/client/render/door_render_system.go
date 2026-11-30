package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

type doorRenderSystem struct {
	*client.GameContext
	texture rendering.Texture
}

func NewDoorRenderSystem(ctx *client.GameContext) system.System {
	return &doorRenderSystem{GameContext: ctx}
}

func (s *doorRenderSystem) Init() {
	s.texture = s.TextureLoader.Load("base").Region(3*64, 128-2, 64, 2)
}

func (s *doorRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()

	for _, entity := range s.DoorCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || component.CollisionsDisabled {
			continue
		}

		bounds := component.Body.CoverBound()
		w, h := bounds.Width(), bounds.Height()

		opts := []rendering.DrawOptionFunc{}
		if h > w {
			w, h = h, w
			opts = append(opts,
				rendering.WithOrigin(32, 32),
				rendering.WithRotation((90+180)*stdmath.Pi/180),
			)
		}

		s.SpriteBatch.Draw(s.texture, bounds.Min.X, bounds.Min.Y, w, h, opts...)
	}

	s.SpriteBatch.End()
}
