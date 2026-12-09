package debug

import (
	"strconv"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// suspicionRenderSystem is part of the debug overlay: it writes the points of suspicion of each
// npc that has any beside it, as the npc overlay writes the letter of its behavior. The mark that
// the player sees has no number.
type suspicionRenderSystem struct {
	*client.GameContext
}

func NewSuspicionRenderSystem(ctx *client.GameContext) system.System {
	return &suspicionRenderSystem{GameContext: ctx}
}

func (s *suspicionRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugSuspicion) {
		return
	}

	view := s.Camera.Bounds()
	s.SpriteBatch.Begin()

	for _, npc := range s.NpcCollection.Entities() {
		points := world.Suspicion(s.World, npc)
		if points == 0 {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
		if !ok || !view.Contains(physicsComponent.Body.Position) {
			continue
		}

		position := physicsComponent.Body.Position
		s.SpriteBatch.DrawText(s.Font, position.X+16, position.Y-18, strconv.FormatInt(points, 10), rendering.WithTextScale(0.3))
	}

	s.SpriteBatch.End()
}
