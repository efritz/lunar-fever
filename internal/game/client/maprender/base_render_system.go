package maprender

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

type baseRenderSystem struct {
	*window.Context
	camera       *camera.Camera
	sprites      *sprites.Set
	tileMap      *maps.TileMap
	baseRenderer *BaseRenderer
	base         func() *navmesh.Base
	debugging    func() bool
}

// NewBaseRenderSystem draws the part of the tile map that the camera shows, and the
// navigation mesh and graph over it whenever debugging reports true. The mesh is asked for
// on every frame and not kept, because the world builds a new one when a wall is breached.
func NewBaseRenderSystem(engineCtx *window.Context, camera *camera.Camera, spriteSet *sprites.Set, tileMap *maps.TileMap, base func() *navmesh.Base, debugging func() bool) system.System {
	return &baseRenderSystem{
		Context:   engineCtx,
		camera:    camera,
		sprites:   spriteSet,
		tileMap:   tileMap,
		base:      base,
		debugging: debugging,
	}
}

func (s *baseRenderSystem) Init() {
	s.baseRenderer = NewBaseRenderer(s.SpriteBatch, s.sprites, s.tileMap, false)
}

func (s *baseRenderSystem) Process(elapsedMs int64) {
	base := s.base()
	s.baseRenderer.Render(s.camera.Bounds(), base.Rooms, base.NavigationGraph, s.debugging())
}
