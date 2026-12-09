package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// watch takes an npc that is watching the body it suspects through an update: it stands where it
// is and turns toward the body, no faster than the steering's maximum turn rate. Its order is
// kept and not followed: the target and the work of its pathfinding component are left as they
// are, so that it goes on to where it was going once it is calm, and only the path it had worked out is
// dropped, since it will have to be worked out from wherever the npc is by then. It does not step aside
// for another body that asks it to: it is a body in the way, like any that stands.
func (s *npcMovementSystem) watch(body *physics.Body, path *PathfindingComponent, subject entity.Entity, elapsedMs int64) {
	path.Waypoints = nil
	path.BlockedMs = 0

	if s.Swept(body.Position) {
		walking.BrakeBody(body, elapsedMs)
	} else {
		body.LinearVelocity = math.Vector{X: 0, Y: 0}
	}

	subjectBody, ok := s.PhysicsComponentManager.GetComponent(subject)
	if !ok {
		return
	}

	away := subjectBody.Body.Position.Sub(body.Position)
	if away.Len() <= 0.0001 {
		return
	}

	dt := float32(elapsedMs) / 1000
	maxDelta := s.Tuning.Steering.MaxTurnRate * dt
	current := body.Orient
	delta := math.Clamp(math.ShortestAngleDiff(current, walking.Facing(away)), -maxDelta, maxDelta)

	if turned := math.NormalizeAngle(current + delta); body.Orient != turned {
		body.SetOrient(turned)
	}
}

// watching returns the body an npc is watching, if it is, and is up to.
func (s *npcMovementSystem) watching(npc entity.Entity) (entity.Entity, bool) {
	if s.Fallen(npc) {
		return entity.Entity{}, false
	}

	return world.Watching(s.World, npc)
}
