package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// reaction is one thing an npc may do about having become wary of the body the player controls. A
// wary npc reacts; a watcher acts against the body it watches (watch.go), which is no reaction. A
// feature that adds a reaction (running, calling for help) adds a row of reactions, and nothing else.
type reaction struct {
	reaction world.Reaction

	// takes returns true if the npc takes the reaction now, for the reason it became wary.
	takes func(s *npcMovementSystem, npc entity.Entity, e world.NpcWaryEvent) bool

	// do sets the npc about it, and returns where to, if it is a place, and false if it could not
	// after all.
	do func(s *npcMovementSystem, npc entity.Entity) (world.Interactable, bool)
}

// reactions are the reactions there are, in the order they are asked: an npc takes the first that
// it takes, and no more, once for each time it becomes wary.
var reactions = []reaction{
	{reaction: world.ReactionAlarm, takes: sawItItself, do: soundTheAlarm},
}

// reportable says, for each cause, whether a wary npc of that cause saw something itself and may raise
// an alarm. A feature that adds a cause adds its entry, and a test fails for a cause with none.
var reportable = map[world.Cause]bool{
	// Made wary by a watcher near it or the console: it has nothing of its own to report, and a base
	// whose every neighbor of a watcher ran for the alarm would answer one sighting with a crowd
	world.CauseNone: false,

	// What it saw the body do
	world.CauseRunning:    true,
	world.CauseCharge:     true,
	world.CauseInfecting:  true,
	world.CauseOutOfPlace: true,

	// Primed by answering an alarm, which says only that something is wrong: an answer never chains
	// into another raise
	world.CauseAlarm: false,
}

// sawItItself returns true for an npc that became wary from what it saw the body do, by the cause
// it became wary for (reportable).
func sawItItself(_ *npcMovementSystem, _ entity.Entity, e world.NpcWaryEvent) bool {
	return reportable[e.Cause]
}

// onWary has an npc that has become wary take the first reaction of the table that it takes, and
// announces it.
func (s *npcMovementSystem) onWary(e world.NpcWaryEvent) {
	if _, ok := s.PathfindingComponentManager.GetComponent(e.Observer); !ok {
		return
	}

	for _, row := range reactions {
		if !row.takes(s, e.Observer, e) {
			continue
		}

		if target, ok := row.do(s, e.Observer); ok {
			s.NpcReacted.Publish(world.NpcReactedEvent{Npc: e.Observer, Reaction: row.reaction, Tile: target.Tile})
			return
		}
	}
}

// soundTheAlarm tells an npc to raise the nearest alarm (nearestAlarm). It does nothing, and returns
// false, in a base with no alarm it can walk to.
func soundTheAlarm(s *npcMovementSystem, npc entity.Entity) (world.Interactable, bool) {
	alarm, ok := s.nearestAlarm(npc)
	if !ok {
		return world.Interactable{}, false
	}

	target := world.Interactable{Kind: world.InteractableAlarm, Position: alarm.Position, Tile: alarm.Tile}
	if !Tell(s.World, npc, target, world.ActionRaiseAlarm) {
		return world.Interactable{}, false
	}

	return target, true
}

// nearestAlarm returns the alarm that is the shortest walk from an npc, by the way it would plan
// there, through the doors it may go through: an alarm beyond a wall is as far as the way round it.
// Of two as far, the one added first. An alarm that is raised is passed over: it is answered already
// (answer.go), and raising it again would do nothing. It returns false if no alarm that is not raised
// can be walked to.
func (s *npcMovementSystem) nearestAlarm(npc entity.Entity) (world.Alarm, bool) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return world.Alarm{}, false
	}

	path, ok := s.PathfindingComponentManager.GetComponent(npc)
	if !ok {
		return world.Alarm{}, false
	}

	position := physicsComponent.Body.Position
	enter := s.entering(path, position)

	var (
		nearest world.Alarm
		best    float32
		found   bool
	)

	for _, alarm := range s.Alarms() {
		if alarm.Raised {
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

	return nearest, found
}

// walkLength is the length of a walk from a position through waypoints.
func walkLength(from math.Vector, waypoints []math.Vector) float32 {
	var length float32
	for _, point := range waypoints {
		length += point.Sub(from).Len()
		from = point
	}

	return length
}
