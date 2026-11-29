package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
)

// A standoff is two npcs that have each stopped for the other. These decide which of the two
// gives up: by getting out of the way (yields), or by waiting for the other to look for
// another way around (waitsFor).

const (
	// backOutDelayMs is how long an npc in a lane stays stopped by one coming the other way
	// before one of the two backs out.
	backOutDelayMs = int64(500)

	// standoffDelayMs is how long two npcs in the open stay stopped by each other before one
	// of them gets out of the way.
	standoffDelayMs = int64(1000)
)

// stoppedBy returns the position of an npc, and whether it has been stopped by the given body.
func (s *npcMovementSystem) stoppedBy(npc, body entity.Entity) (math.Vector, bool) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return math.Vector{}, false
	}
	pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(npc)
	if !ok {
		return math.Vector{}, false
	}

	return physicsComponent.Body.Position, pathfindingComponent.BlockedMs > 0 && pathfindingComponent.BlockedBy == body
}

// yields returns true if an npc should get out of the way of the npc that has stopped it. It
// does so if that npc is trying to get past it and will not or cannot get out of the way
// itself: one that does not step aside, or that is already getting out of the way of a third
// npc, or that is in a lane while this one is not. Of two in a lane, the one that backs out
// is the one with less far to go to get out of it. Of two in the open, where they can usually
// get around each other, the one created last gives up first.
func (s *npcMovementSystem) yields(npc entity.Entity, component *PathfindingComponent) bool {
	if component.BlockedMs < backOutDelayMs || !s.canStepAside(npc, component) {
		return false
	}

	other, ok := s.PathfindingComponentManager.GetComponent(component.BlockedBy)
	if !ok {
		return false
	}
	if _, stopped := s.stoppedBy(component.BlockedBy, npc); !stopped {
		return false
	}

	if !other.Behavior.traits().stepsAside || (other.stepAside.forLane && other.stepAside.position != nil) {
		return true
	}

	mine, theirs := component.laneRetreat, other.laneRetreat
	switch {
	case mine >= 0 && theirs >= 0:
		return mine < theirs || (mine == theirs && npc.ID > component.BlockedBy.ID)
	case mine >= 0:
		return false
	case theirs >= 0:
		return true
	default:
		return component.BlockedMs >= standoffDelayMs && npc.ID > component.BlockedBy.ID
	}
}

// canStepAside returns true if an npc is able and willing to move out of another's way.
func (s *npcMovementSystem) canStepAside(npc entity.Entity, component *PathfindingComponent) bool {
	if healthComponent, ok := s.HealthComponentManager.GetComponent(npc); ok && healthComponent.Health <= 0 {
		return false
	}

	return component.Behavior.traits().stepsAside
}

// waitsFor returns true if an npc should wait for the body in its way instead of looking for
// another way around it. Two npcs that have stopped for one another would otherwise both turn
// back, so the one created first waits for the other to do so.
func (s *npcMovementSystem) waitsFor(npc, blocker entity.Entity) bool {
	other, ok := s.PathfindingComponentManager.GetComponent(blocker)
	if !ok {
		return false
	}

	return other.Behavior.traits().reroutes && other.BlockedMs > 0 && other.BlockedBy == npc && npc.ID < blocker.ID
}
