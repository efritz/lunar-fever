package debug

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// breachTargetRenderSystem is part of the debug overlay: it marks the wall or door that the
// breach key would take away, which is the one under the mouse. It picks the edge the way
// the breach key system does, so what is marked is what goes.
type breachTargetRenderSystem struct {
	*client.GameContext
}

func NewBreachTargetRenderSystem(ctx *client.GameContext) system.System {
	return &breachTargetRenderSystem{GameContext: ctx}
}

func (s *breachTargetRenderSystem) Process(elapsedMs int64) {
	if !s.Debug {
		return
	}

	target, ok := pickBreachTarget(s.TileMap, s.Camera.Unproject(s.Mouse.Position()))
	if !ok {
		return
	}

	mark := edgeMark(target)

	s.SpriteBatch.Begin()
	s.SpriteBatch.FillRect(mark.Min.X, mark.Min.Y, mark.Width(), mark.Height(), rendering.Color{R: 1, G: 0.15, B: 0.15, A: 0.9})
	s.SpriteBatch.End()
}
