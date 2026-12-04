package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

type regolithRenderSystem struct {
	*client.GameContext
	textures []rendering.Texture
}

func NewRegolithRenderSystem(ctx *client.GameContext) system.System {
	return &regolithRenderSystem{GameContext: ctx}
}

func (s *regolithRenderSystem) Init() {
	texture := s.TextureLoader.Load("world/regolith")
	s.textures = append(s.textures, texture.Region(0, 0, 71, 71))
	s.textures = append(s.textures, texture.Region(0, 71, 141, 141))
	s.textures = append(s.textures, texture.Region(0, 71+141, 373, 373))
}

func (s *regolithRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()
	for _, texture := range s.textures {
		s.drawRegolith(texture)
	}
	s.SpriteBatch.End()
}

func (s *regolithRenderSystem) drawRegolith(texture rendering.Texture) {
	view := s.Camera.Bounds()

	w := int((texture.U2 - texture.U1) * texture.Width)
	h := int((texture.V2 - texture.V1) * texture.Height)

	startX := math.PrevMultiple(int(view.Min.X), int(w))
	startY := math.PrevMultiple(int(view.Min.Y), int(h))

	for i := 0; startX+i <= int(view.Max.X); i += w {
		for j := 0; startY+j <= int(view.Max.Y); j += h {
			s.SpriteBatch.Draw(texture, float32(startX+i), float32(startY+j), float32(w), float32(h))
		}
	}
}
