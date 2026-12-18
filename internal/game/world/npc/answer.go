package npc

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// onAlarmRaised sends one npc to answer an alarm that has been raised: of the scientists that may
// answer (mayAnswer), those within Tuning.Answer.Reach of the alarm in a straight line are asked for
// their walk to it, by the way each would plan there through the doors it may go through, and the one
// with the shortest walk no longer than Reach answers. Of two as long, the first in the scientist
// collection. With none in reach, none answers.
func (s *npcMovementSystem) onAlarmRaised(e world.AlarmRaisedEvent) {
	alarm, ok := s.AlarmOn(e.Tile)
	if !ok {
		return
	}

	reach := s.Tuning.Answer.Reach

	var (
		answerer entity.Entity
		best     float32
		found    bool
	)

	for _, scientist := range s.ScientistCollection.Entities() {
		if scientist == e.By || !s.mayAnswer(scientist) {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		position := physicsComponent.Body.Position
		if position.Sub(alarm.Position).Len() > reach {
			continue
		}

		path, ok := s.PathfindingComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		waypoints, _, ok := s.Mesh().PlanWhere(position, alarm.Position, nil, s.entering(path, position))
		if !ok {
			continue
		}

		if length := walkLength(position, waypoints); length <= reach && (!found || length < best) {
			answerer, best, found = scientist, length, true
		}
	}

	if found {
		s.sendToAnswer(answerer, alarm)
	}
}

// mayAnswer returns true for a scientist that may be sent to answer an alarm: an npc that is up, not
// infected, not the body the player holds, not watching, not answering one already, and not on its
// way to raise an alarm itself, which has something of its own to report.
func (s *npcMovementSystem) mayAnswer(scientist entity.Entity) bool {
	if s.Fallen(scientist) || s.Infected(scientist) {
		return false
	}

	if controlled, ok := s.Controlled(); ok && controlled == scientist {
		return false
	}

	if _, watching := world.Watching(s.World, scientist); watching {
		return false
	}

	if _, answering := s.AnswerComponentManager.GetComponent(scientist); answering {
		return false
	}

	path, ok := s.PathfindingComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	return path.Work.State != WorkWalking || path.Work.Action != world.ActionRaiseAlarm
}

// sendToAnswer gives an npc the answer of an alarm, and the middle of the alarm's tile as its target,
// which breaks its routine as any order that is not the routine's does. What it was told to work at
// is let go.
func (s *npcMovementSystem) sendToAnswer(npc entity.Entity, alarm world.Alarm) {
	path, ok := s.PathfindingComponentManager.GetComponent(npc)
	if !ok {
		return
	}

	answer := &world.AnswerComponent{Tile: alarm.Tile, Phase: world.AnswerWalking, RemainingMs: s.Tuning.Answer.GiveUpMs, Target: alarm.Position}
	s.AnswerComponentManager.AddComponent(npc, answer)

	path.Work = Work{}
	path.Target = &answer.Target
}

// answers takes each answerer through an update of its answer, before any npc is moved.
func (s *npcMovementSystem) answers(elapsedMs int64) {
	for _, npc := range s.NpcCollection.Entities() {
		answer, ok := s.AnswerComponentManager.GetComponent(npc)
		if !ok {
			continue
		}

		path, ok := s.PathfindingComponentManager.GetComponent(npc)
		if !ok || s.answerBroken(npc, answer, path) {
			s.dropAnswer(npc, answer, path)
			continue
		}

		if answer.Phase == world.AnswerWalking {
			s.walkToAnswer(npc, answer, path, elapsedMs)
		}
	}
}

// answerBroken returns true for an answer that has ended other than by its look: the answerer has
// fallen, is infected, is the body the player holds, or has begun to watch; it has been given another
// target (the console's send); or the alarm has been reset.
func (s *npcMovementSystem) answerBroken(npc entity.Entity, answer *world.AnswerComponent, path *PathfindingComponent) bool {
	if s.Fallen(npc) || s.Infected(npc) {
		return true
	}

	if controlled, ok := s.Controlled(); ok && controlled == npc {
		return true
	}

	if _, watching := world.Watching(s.World, npc); watching {
		return true
	}

	if alarm, ok := s.AlarmOn(answer.Tile); !ok || !alarm.Raised {
		return true
	}

	if answer.Phase == world.AnswerWalking {
		return path.Target != nil && path.Target != &answer.Target
	}

	return path.Target != nil
}

// walkToAnswer has an answerer begin to look once it is within Tuning.Answer.ArriveReach of the
// middle of the alarm's tile and standing, or its walk has ended anywhere (another body is on the
// tile, or there is no way), or it has walked for GiveUpMs.
func (s *npcMovementSystem) walkToAnswer(npc entity.Entity, answer *world.AnswerComponent, path *PathfindingComponent, elapsedMs int64) {
	answer.RemainingMs -= elapsedMs

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return
	}

	body := physicsComponent.Body
	near := body.Position.Sub(answer.Target).Len() <= s.Tuning.Answer.ArriveReach && body.LinearVelocity.Len() < world.StandingSpeed

	if !near && path.Target != nil && answer.RemainingMs > 0 {
		return
	}

	path.Target = nil
	answer.Phase, answer.RemainingMs = world.AnswerLooking, 0
}

// dropAnswer ends an answer that was broken: the component is taken, and the walk to the alarm, if it
// is still the npc's, is let go.
func (s *npcMovementSystem) dropAnswer(npc entity.Entity, answer *world.AnswerComponent, path *PathfindingComponent) {
	if path != nil && path.Target == &answer.Target {
		path.Target = nil
	}

	s.AnswerComponentManager.RemoveComponent(npc)
}
