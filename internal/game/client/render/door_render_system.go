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

// lockedDoorColor tints the texture of a door that is locked.
var lockedDoorColor = rendering.Color{1, 0.35, 0.3, 1}

func (s *doorRenderSystem) Init() {
	s.texture = s.TextureLoader.Load("world/base").Region(3*64, 128-2, 64, 2)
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

		// The options are filled in here and not handed over as functions: a slice of
		// them, and each function in it, would be made anew for every door on every frame.
		options := rendering.DrawOptions{Color: rendering.White, ScaleX: 1, ScaleY: 1}
		if h > w {
			w, h = h, w
			options.OriginX, options.OriginY = 32, 32
			options.Rotation = (90 + 180) * stdmath.Pi / 180
		}

		// A locked door is drawn in red, so that it can be told from one that will open
		if doorComponent, ok := s.DoorComponentManager.GetComponent(entity); ok && doorComponent.Locked {
			options.Color = lockedDoorColor
		}

		s.SpriteBatch.DrawWithOptions(s.texture, bounds.Min.X, bounds.Min.Y, w, h, options)
	}

	s.SpriteBatch.End()
}
