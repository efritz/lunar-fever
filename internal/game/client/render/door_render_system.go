package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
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

// refusedDoorColor tints the texture of a door that an air lock keeps shut for someone who is
// at it, which is not red, as a lock is.
var refusedDoorColor = rendering.Color{1, 0.75, 0.25, 1}

func (s *doorRenderSystem) Init() {
	s.texture = s.Sprites.Door
}

// doorColor returns the color a shut door is drawn in: its own, unless it is locked or an air
// lock is keeping it shut. A lock comes first, since the door will not open when the rules do.
func doorColor(doorComponent *world.DoorComponent) rendering.Color {
	switch {
	case doorComponent.Locked:
		return lockedDoorColor
	case doorComponent.Refused:
		return refusedDoorColor
	default:
		return rendering.White
	}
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

		// A locked door is drawn in red, so that it can be told from one that will open, and
		// one that an air lock refuses in amber
		if doorComponent, ok := s.DoorComponentManager.GetComponent(entity); ok {
			options.Color = doorColor(doorComponent)
		}

		s.SpriteBatch.DrawWithOptions(s.texture, bounds.Min.X, bounds.Min.Y, w, h, options)
	}

	s.SpriteBatch.End()
}
