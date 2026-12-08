package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// InfectionReach is how near the middle of the controlled body the middle of a scientist has
// to be to be infected by it: a tile and a half.
const InfectionReach = float32(constants.TileSize * 3 / 2)

// InfectionStartedEvent says that the controlled body has begun to infect a scientist. It is
// announced when the body has a target it did not have an update ago, and again if the target
// changes: a target that goes out of reach and comes back begins again.
type InfectionStartedEvent struct {
	Source entity.Entity
	Target entity.Entity
}

// InfectionCompletedEvent says that the controlled body has infected a scientist: it is
// announced after Infect has announced the infection.
type InfectionCompletedEvent struct {
	Source entity.Entity
	Target entity.Entity
}

// Infecting is the infection under way: who is infecting whom, and how long of the whole, which
// is Tuning.Body.InfectionMs as of the last update, it has taken.
type Infecting struct {
	Source    entity.Entity
	Target    entity.Entity
	ElapsedMs int64
	TotalMs   int64
}

// Progress returns how much of the infection is done, from zero to one.
func (i Infecting) Progress() float32 {
	if i.TotalMs <= 0 {
		return 1
	}

	return min(1, float32(i.ElapsedMs)/float32(i.TotalMs))
}

// Infecting returns the infection that is under way, which is false if the controlled body
// has nobody in reach to infect.
func (w *World) Infecting() (Infecting, bool) {
	return w.infecting, w.infectingNow
}

// infectionSystem infects the scientist nearest to the controlled body, if the body is
// infected, when it has stayed within reach of them for Tuning.Body.InfectionMs. It runs after the
// controllers and before the npcs, so that it sees where the update has left everyone.
// The time is the time each update is told, so the result is the same at any rate.
type infectionSystem struct {
	*World

	// source, target, from, to, and blocked are what the callback of the index reads and
	// sets when it looks for what is between two bodies, kept here so that it does not allocate.
	source, target entity.Entity
	from, to       math.Vector
	blocked        bool
	visit          func(e entity.Entity, bounds math.Rect) bool
}

func NewInfectionSystem(ctx *World) system.System {
	s := &infectionSystem{World: ctx}
	s.visit = s.visitBetween

	return s
}

func (s *infectionSystem) Process(elapsedMs int64) {
	source, ok := s.carrier()
	if !ok {
		s.infectingNow = false
		return
	}

	target, found := s.nearest(source)
	if !found {
		s.infectingNow = false
		return
	}

	if !s.infectingNow || s.infecting.Target != target || s.infecting.Source != source {
		s.infecting = Infecting{Source: source, Target: target}
		s.infectingNow = true
		s.InfectionStarted.Publish(InfectionStartedEvent{Source: source, Target: target})
	}

	s.infecting.ElapsedMs += elapsedMs
	s.infecting.TotalMs = s.Tuning.Body.InfectionMs
	if s.infecting.ElapsedMs < s.infecting.TotalMs {
		return
	}

	s.infectingNow = false
	if Infect(s.World, target) {
		s.InfectionCompleted.Publish(InfectionCompletedEvent{Source: source, Target: target})
	}
}

// carrier returns the controlled body if it can infect: it is infected, it has not fallen,
// it is not sealed in a suit, and it is not at the wheel of the rover.
func (s *infectionSystem) carrier() (entity.Entity, bool) {
	source, ok := s.Controlled()
	if !ok || !s.Infected(source) || s.Fallen(source) || Sealed(s.World, source) {
		return entity.Entity{}, false
	}

	if _, driving := Driving(s.World, source); driving {
		return entity.Entity{}, false
	}

	return source, true
}

// nearest returns the scientist nearest to the source who can be infected, within reach and
// with nothing that collides between them. Of two as near as each other it is the first in
// the order of the scientists.
func (s *infectionSystem) nearest(source entity.Entity) (entity.Entity, bool) {
	sourceBody, ok := s.PhysicsComponentManager.GetComponent(source)
	if !ok {
		return entity.Entity{}, false
	}

	var nearest entity.Entity
	nearestDistance, found := InfectionReach, false

	for _, candidate := range s.ScientistCollection.Entities() {
		if candidate == source || !CanInfect(s.World, candidate) || Sealed(s.World, candidate) {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(candidate)
		if !ok {
			continue
		}

		distance := physicsComponent.Body.Position.Sub(sourceBody.Body.Position).Len()
		if distance > nearestDistance || (found && distance == nearestDistance) {
			continue
		}

		// The body of a scientist in the rover collides with nothing, and is not reached
		if _, driving := Driving(s.World, candidate); driving {
			continue
		}

		if !s.clearBetween(source, candidate, sourceBody.Body.Position, physicsComponent.Body.Position) {
			continue
		}

		nearest, nearestDistance, found = candidate, distance, true
	}

	return nearest, found
}

// clearBetween returns true if no wall, closed door, or fixture stands between two bodies.
func (s *infectionSystem) clearBetween(source, target entity.Entity, from, to math.Vector) bool {
	s.source, s.target, s.from, s.to, s.blocked = source, target, from, to, false
	s.BodyIndex.Query(math.BoundsOf(from, to), s.visit)

	return !s.blocked
}

// visitBetween notes a body that stops the line between the bodies being looked at: one that
// nothing moves, and that is not a scientist who has fallen or something that lies on the
// floor.
func (s *infectionSystem) visitBetween(e entity.Entity, bounds math.Rect) bool {
	if e == s.source || e == s.target || !bounds.IntersectsSegment(s.from, s.to) {
		return true
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e)
	if !ok || !physicsComponent.Body.Static() {
		return true
	}

	if s.GroupManager.HasGroup(e, constants.KindScientist) || s.GroupManager.HasGroup(e, constants.KindObject) {
		return true
	}

	s.blocked = true
	return false
}
