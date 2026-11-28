package maprender

import (
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

type baseRenderSystem struct {
	*engine.Context
	tileMap      *maps.TileMap
	baseRenderer *BaseRenderer
	base         *maps.Base
	debugging    func() bool
}

// NewBaseRenderSystem draws the tile map, and the navigation mesh and graph over it whenever
// debugging reports true.
func NewBaseRenderSystem(engineCtx *engine.Context, tileMap *maps.TileMap, base *maps.Base, debugging func() bool) system.System {
	return &baseRenderSystem{
		Context:   engineCtx,
		tileMap:   tileMap,
		base:      base,
		debugging: debugging,
	}
}

func (s *baseRenderSystem) Init() {
	s.baseRenderer = NewBaseRenderer(s.SpriteBatch, s.TextureLoader, s.tileMap, false)
}

func (s *baseRenderSystem) Exit() {}

func (s *baseRenderSystem) Process(elapsedMs int64) {
	x1, y1, x2, y2 := s.Camera.Bounds()
	s.baseRenderer.Render(x1, y1, x2, y2, s.base.Rooms, s.base.NavigationGraph, s.debugging())
}
