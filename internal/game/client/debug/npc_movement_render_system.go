package debug

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

// npcMovementRenderSystem is part of the debug overlay: it draws the path each npc is
// following and the spots it is avoiding.
type npcMovementRenderSystem struct {
	*client.GameContext
}

func NewNpcMovementRenderSystem(ctx *client.GameContext) system.System {
	return &npcMovementRenderSystem{GameContext: ctx}
}

func (s *npcMovementRenderSystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugPaths) {
		return
	}

	s.SpriteBatch.Begin()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		// Mark the spots that the npc is avoiding because it found them blocked
		for _, spot := range pathfindingComponent.BlockedSpots() {
			s.SpriteBatch.FillRect(spot.X-6, spot.Y-6, 12, 12, rendering.Color{R: 1, G: 0, B: 0, A: 1})
		}

		prev := physicsComponent.Body.Position
		for _, waypoint := range pathfindingComponent.Waypoints {
			size := float32(8)

			var collisions []navmesh.Edge
			for _, obstacle := range s.Base.NavigationGraph.Obstacles {
				if waypoint.Equal(obstacle.From) || waypoint.Equal(obstacle.To) {
					collisions = append(collisions, obstacle)
				}
			}

			for _, co := range collisions {
				minX := min(co.From.X, co.To.X)
				maxX := max(co.From.X, co.To.X)
				minY := min(co.From.Y, co.To.Y)
				maxY := max(co.From.Y, co.To.Y)

				s.SpriteBatch.FillRect(minX, minY, maxX-minX+5, maxY-minY+5, rendering.Color{1, 0, 0, 1})
			}

			s.SpriteBatch.FillRect(waypoint.X, waypoint.Y, size, size, rendering.Color{0, 1, 1, 1}, rendering.WithOrigin(size/2, size/2))
			s.SpriteBatch.DrawLine(prev, waypoint, 2, rendering.Color{0, 1, 1, 1})

			prev = waypoint
		}
	}

	s.SpriteBatch.End()
}
