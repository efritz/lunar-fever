package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
)

// npcMovementRenderSystem is part of the debug overlay: it draws the path each npc is
// following and the spots it is avoiding.
type npcMovementRenderSystem struct {
	*GameContext
	emptyTexture rendering.Texture
}

func NewNpcMovementRenderSystem(ctx *GameContext) system.System {
	return &npcMovementRenderSystem{GameContext: ctx}
}

func (s *npcMovementRenderSystem) Init() {
	s.emptyTexture = s.TextureLoader.White()
}

func (s *npcMovementRenderSystem) Process(elapsedMs int64) {
	if !s.Debug {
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
			s.SpriteBatch.Draw(
				s.emptyTexture,
				spot.X-6, spot.Y-6, 12, 12,
				rendering.WithColor(rendering.Color{R: 1, G: 0, B: 0, A: 1}),
			)
		}

		prev := physicsComponent.Body.Position
		for _, waypoint := range pathfindingComponent.Waypoints {
			size := float32(8)
			from := prev
			to := math.Vector{waypoint.X - size/2, waypoint.Y - size/2}

			var collisions []navmesh.Edge
			for _, obstacle := range s.Base.NavigationGraph.Obstacles {
				if waypoint.Equal(obstacle.From) || waypoint.Equal(obstacle.To) {
					collisions = append(collisions, obstacle)
				}
			}

			for _, co := range collisions {
				minX := math.Min(co.From.X, co.To.X)
				maxX := math.Max(co.From.X, co.To.X)
				minY := math.Min(co.From.Y, co.To.Y)
				maxY := math.Max(co.From.Y, co.To.Y)

				s.SpriteBatch.Draw(
					s.emptyTexture,
					minX, minY, maxX-minX+5, maxY-minY+5,
					rendering.WithColor(rendering.Color{1, 0, 0, 1}),
				)
			}

			edge := to.Sub(from)

			s.SpriteBatch.Draw(
				s.emptyTexture,
				to.X+size/2, to.Y+size/2, size, size,
				rendering.WithOrigin(size/2, size/2),
				rendering.WithColor(rendering.Color{0, 1, 1, 1}),
			)

			s.SpriteBatch.DrawLine(s.emptyTexture, from.X+size/2, from.Y+size/2, edge, 2, rendering.Color{0, 1, 1, 1})

			prev = waypoint
		}
	}

	s.SpriteBatch.End()
}
