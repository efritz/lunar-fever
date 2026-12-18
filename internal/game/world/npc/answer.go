package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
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

		switch answer.Phase {
		case world.AnswerWalking:
			s.walkToAnswer(npc, answer, path, elapsedMs)
		case world.AnswerLooking:
			s.lookAtAlarm(npc, answer, elapsedMs)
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
	answer.Phase, answer.RemainingMs = world.AnswerLooking, s.Tuning.Answer.LookMs
	world.InterruptRoutine(s.World, npc, s.Tuning.Answer.LookMs)
}

// lookAtAlarm counts down the look of an answerer, which sees all round while it looks (the suspicion
// system's cone), and at the end of it clears the alarm: it is put back (world.ResetAlarm), so that the
// siren stops, and the answer is announced cleared. One that began to watch during the look was dropped
// before this, and leaves the alarm raised. Its routine, held off for the look, resets as after any
// order.
func (s *npcMovementSystem) lookAtAlarm(npc entity.Entity, answer *world.AnswerComponent, elapsedMs int64) {
	answer.RemainingMs -= elapsedMs
	if answer.RemainingMs > 0 {
		return
	}

	world.ResetAlarm(s.World, answer.Tile)
	s.AnswerComponentManager.RemoveComponent(npc)
	s.AlarmAnswered.Publish(world.AlarmAnsweredEvent{By: npc, Tile: answer.Tile, Cleared: true})
}

// look takes an answerer that is looking through an update: it stands where it arrived and turns in
// place at Tuning.Answer.LookTurnPerSecond, which is for show, since it sees all round. As a watcher,
// it does not step aside for another body that asks it to.
func (s *npcMovementSystem) look(body *physics.Body, path *PathfindingComponent, elapsedMs int64) {
	path.Waypoints = nil
	path.BlockedMs = 0

	if s.Swept(body.Position) {
		walking.BrakeBody(body, elapsedMs)
	} else {
		body.LinearVelocity = math.Vector{X: 0, Y: 0}
	}

	turn := s.Tuning.Answer.LookTurnPerSecond * float32(elapsedMs) / 1000
	body.SetOrient(math.NormalizeAngle(body.Orient + turn))
}

// looking returns true for an answerer that is looking at its alarm.
func (s *npcMovementSystem) looking(npc entity.Entity) bool {
	answer, ok := s.AnswerComponentManager.GetComponent(npc)
	return ok && answer.Phase == world.AnswerLooking
}

// dropAnswer ends an answer that was broken, and announces it not cleared: the component is taken, the
// walk to the alarm, if it is still the npc's, is let go, and a routine held off for the look goes on.
func (s *npcMovementSystem) dropAnswer(npc entity.Entity, answer *world.AnswerComponent, path *PathfindingComponent) {
	if path != nil && path.Target == &answer.Target {
		path.Target = nil
	}

	if answer.Phase == world.AnswerLooking {
		world.ResumeRoutine(s.World, npc)
	}

	s.AnswerComponentManager.RemoveComponent(npc)
	s.AlarmAnswered.Publish(world.AlarmAnsweredEvent{By: npc, Tile: answer.Tile, Cleared: false})
}

// Answer sends an npc to answer the raised alarm that is the shortest walk from it, whatever the
// reach, as the console's answer does. It returns the alarm's tile, and false, sending nobody, if no
// alarm is raised that it can walk to, or it may not answer (it is fallen, infected, held, watching,
// answering already, or on its way to raise an alarm).
func Answer(ctx *world.World, npc entity.Entity) (maps.Tile, bool) {
	s := newMovementSystem(ctx)
	if !s.mayAnswer(npc) {
		return maps.Tile{}, false
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return maps.Tile{}, false
	}

	path, ok := s.PathfindingComponentManager.GetComponent(npc)
	if !ok {
		return maps.Tile{}, false
	}

	position := physicsComponent.Body.Position
	enter := s.entering(path, position)

	var (
		nearest world.Alarm
		best    float32
		found   bool
	)

	for _, alarm := range s.Alarms() {
		if !alarm.Raised {
			continue
		}

		waypoints, _, ok := s.Mesh().PlanWhere(position, alarm.Position, nil, enter)
		if !ok {
			continue
		}

		if length := walkLength(position, waypoints); !found || length < best {
			nearest, best, found = alarm, length, true
		}
	}

	if !found {
		return maps.Tile{}, false
	}

	s.sendToAnswer(npc, nearest)

	return nearest.Tile, true
}
