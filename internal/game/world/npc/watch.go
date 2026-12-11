package npc

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// watch takes an npc that is watching the body it suspects through an update: it turns toward the
// body, no faster than the steering's maximum turn rate, and stands where it is, or backs away from
// the body while it is within Tuning.Suspicion.KeepAway, at BackAwayFactor of a walk, so that an
// infection is not kept in reach of it. It backs the way that takes it furthest from the body, which
// is straight away where nothing is in the way and along a wall or out of a corner where something is
// (backAwayDirection): a watcher is cornered only where it has no way off but toward the body. Backing is a velocity and not a path, so it
// goes through an open doorway as a walk does. Its order is kept and not followed: the target and the work of its pathfinding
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
		walking.SteerBody(body, s.backAwayDirection(body, subject, from.Divs(distance)).Muls(tuning.BackAwayFactor), elapsedMs)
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

// backAwayTurn is the step between the ways a backing watcher weighs, and backAwayTurns how many
// steps to either side of straight away it weighs: thirty degrees, out to a hundred and twenty, so
// that a watcher in a corner goes along a wall even when that takes it a little toward the body, and
// never past the body. backAwaySteps is how many of Tuning.Suspicion.BackAwayProbe it looks along
// each, and backAwayKeep how much further from the body, in units, the way it is going already counts
// for, so that two ways that are nearly as good do not have it turn back and forth.
const (
	backAwayTurn  = float32(stdmath.Pi / 6)
	backAwayTurns = 4
	backAwaySteps = 4
	backAwayKeep  = float32(16)
)

// backAwayDirection returns the way, of unit length, that a watcher backs. It looks along each way
// of a fan about straight away from the body (away), as far as the floor is walkable and no wall,
// shut door, or fixture stands before it, up to backAwaySteps of BackAwayProbe, and takes the one
// that would leave it furthest from the body, the nearest to straight away of those that tie. One
// that cannot go even a probe that way does not count. With none, it is cornered, and pushes straight
// away against what stops it. The subject is passed as both ends of the look for a wall, since it is
// a scientist and blocks nothing.
func (s *npcMovementSystem) backAwayDirection(body *physics.Body, subject entity.Entity, away math.Vector) math.Vector {
	probe := s.Tuning.Suspicion.BackAwayProbe
	s.nearby = s.Mesh().Within(body.Position, probe*backAwaySteps, s.nearby[:0])

	subjectBody, ok := s.PhysicsComponentManager.GetComponent(subject)
	if !ok {
		return away
	}

	var going math.Vector
	if speed := body.LinearVelocity.Len(); speed > constants.RestingSpeed {
		going = body.LinearVelocity.Divs(speed)
	}

	best, bestScore := away, float32(-1)
	for i := 0; i <= 2*backAwayTurns; i++ {
		// 0, +1, -1, +2, -2, ... turns, so that the nearest to straight away wins a tie
		turn := float32((i+1)/2) * backAwayTurn
		if i%2 == 0 {
			turn = -turn
		}

		direction := away.Rotate(turn)

		reach := 0
		for step := 1; step <= backAwaySteps; step++ {
			if !navmesh.OnMesh(s.nearby, body.Position.Add(direction.Muls(probe*float32(step)))) {
				break
			}

			reach = step
		}

		end := body.Position.Add(direction.Muls(probe * float32(reach)))
		if reach == 0 || !s.ClearBetween(subject, subject, body.Position, end) {
			continue
		}

		if score := end.Sub(subjectBody.Body.Position).Len() + backAwayKeep*direction.Dot(going); score > bestScore {
			best, bestScore = direction, score
		}
	}

	return best
}

// watching returns the body an npc is watching, if it is, and is up to.
func (s *npcMovementSystem) watching(npc entity.Entity) (entity.Entity, bool) {
	if s.Fallen(npc) {
		return entity.Entity{}, false
	}

	return world.Watching(s.World, npc)
}

// flee takes a robot that flees the body the player controls through an update: it goes the way that takes it
// furthest from the body (backAwayDirection, as a watcher backs), at Tuning.Robot.FleeFactor of a
// walk, and turns to face where it is going, no faster than the steering's maximum turn rate. Like a
// watcher's, its order is kept and not followed, and only the path it had worked out is dropped.
func (s *npcMovementSystem) flee(body *physics.Body, path *PathfindingComponent, from entity.Entity, elapsedMs int64) {
	path.Waypoints = nil
	path.BlockedMs = 0

	fromBody, ok := s.PhysicsComponentManager.GetComponent(from)
	if !ok || s.Swept(body.Position) {
		walking.BrakeBody(body, elapsedMs)
		return
	}

	away := body.Position.Sub(fromBody.Body.Position)
	distance := away.Len()
	if distance <= 0.0001 {
		away, distance = body.Rotation.Mul(math.Vector{X: 0, Y: -1}), 1
	}

	direction := s.backAwayDirection(body, from, away.Divs(distance))
	walking.SteerBody(body, direction.Muls(s.Tuning.Robot.FleeFactor), elapsedMs)

	dt := float32(elapsedMs) / 1000
	maxDelta := s.Tuning.Steering.MaxTurnRate * dt
	delta := math.Clamp(math.ShortestAngleDiff(body.Orient, walking.Facing(direction)), -maxDelta, maxDelta)

	if turned := math.NormalizeAngle(body.Orient + delta); body.Orient != turned {
		body.SetOrient(turned)
	}
}
