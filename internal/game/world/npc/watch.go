package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// watch takes an npc that is watching the body it suspects through an update: it turns toward the
// body, no faster than the steering's maximum turn rate, and stands where it is, or backs away from
// the body while it is within Tuning.Suspicion.KeepAway, along the line from the body through the
// npc, at BackAwayFactor of a walk, so that an infection is not kept in reach of it. Backing is a
// velocity and not a path: a wall stops it as it stops any body, and a watcher with its back to one
// is cornered. Its order is kept and not followed: the target and the work of its pathfinding
// component are left as they are, so that it goes on to where it was going once it is calm, and only
// the path it had worked out is dropped, since it will have to be worked out from wherever the npc is
// by then. It does not step aside for another body that asks it to: it is a body in the way, like any
// that stands.
func (s *npcMovementSystem) watch(body *physics.Body, path *PathfindingComponent, subject entity.Entity, elapsedMs int64) {
	path.Waypoints = nil
	path.BlockedMs = 0

	subjectBody, hasSubject := s.PhysicsComponentManager.GetComponent(subject)

	var from math.Vector
	if hasSubject {
		from = body.Position.Sub(subjectBody.Body.Position)
	}

	tuning := &s.Tuning.Suspicion
	distance := from.Len()

	switch {
	case s.Swept(body.Position):
		walking.BrakeBody(body, elapsedMs)
	case hasSubject && distance > 0.0001 && distance < tuning.KeepAway:
		walking.SteerBody(body, from.Muls(tuning.BackAwayFactor/distance), elapsedMs)
	default:
		body.LinearVelocity = math.Vector{X: 0, Y: 0}
	}

	if !hasSubject || distance <= 0.0001 {
		return
	}

	dt := float32(elapsedMs) / 1000
	maxDelta := s.Tuning.Steering.MaxTurnRate * dt
	current := body.Orient
	delta := math.Clamp(math.ShortestAngleDiff(current, walking.Facing(from.Muls(-1))), -maxDelta, maxDelta)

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
