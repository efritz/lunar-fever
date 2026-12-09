package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// sightScan is what the world looks for between two bodies: a wall, a shut door, or a fixture.
// Its fields are what the callback of the body index reads and sets, kept here so that a look
// does not allocate. The world has one, and a look is made and finished before the next.
type sightScan struct {
	*World

	source, target entity.Entity
	from, to       math.Vector
	blocked        bool
	visit          func(e entity.Entity, bounds math.Rect) bool
}

func (s *sightScan) init(w *World) {
	s.World = w
	s.visit = s.visitBetween
}

// ClearBetween returns true if no wall, closed door, or fixture stands between two bodies, which
// are where from and to say. A scientist, whether up or fallen, and an object on the floor
// stop nothing: a line is blocked by what nothing moves.
func (w *World) ClearBetween(source, target entity.Entity, from, to math.Vector) bool {
	s := &w.sight
	s.source, s.target, s.from, s.to, s.blocked = source, target, from, to, false
	w.BodyIndex.Query(math.BoundsOf(from, to), s.visit)

	return !s.blocked
}

// visitBetween notes a body that stops the line between the bodies being looked at: one that
// nothing moves, that is not a door that is open (its collisions are off), and that is not a
// scientist who has fallen or something that lies on the floor.
func (s *sightScan) visitBetween(e entity.Entity, bounds math.Rect) bool {
	if e == s.source || e == s.target || !bounds.IntersectsSegment(s.from, s.to) {
		return true
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e)
	if !ok || !physicsComponent.Body.Static() || physicsComponent.CollisionsDisabled {
		return true
	}

	if s.GroupManager.HasGroup(e, constants.KindScientist) || s.GroupManager.HasGroup(e, constants.KindObject) {
		return true
	}

	s.blocked = true
	return false
}

// Sees returns true if an observer sees a subject: the middles of their bodies are no further
// apart than reach, the subject is within halfAngle of either side of the way the observer
// faces (a halfAngle of a half turn or more is no cone), and nothing that does not move stands
// between them (ClearBetween). A body that has no body to see with, or is not there, sees
// nothing.
func (w *World) Sees(observer, subject entity.Entity, reach, halfAngle float32) bool {
	observerBody, ok := w.PhysicsComponentManager.GetComponent(observer)
	if !ok {
		return false
	}

	subjectBody, ok := w.PhysicsComponentManager.GetComponent(subject)
	if !ok {
		return false
	}

	from, to := observerBody.Body.Position, subjectBody.Body.Position
	away := to.Sub(from)
	distance := away.Len()
	if distance > reach {
		return false
	}

	// A body on top of the observer is seen from every side
	if distance > 0 && halfAngle < stdmath.Pi {
		facing := observerBody.Body.Rotation.Mul(math.Vector{X: 0, Y: -1})
		cosine := (facing.X*away.X + facing.Y*away.Y) / distance
		if cosine < float32(stdmath.Cos(float64(halfAngle))) {
			return false
		}
	}

	return w.ClearBetween(observer, subject, from, to)
}
