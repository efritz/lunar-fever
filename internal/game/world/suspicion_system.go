package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// NpcAlertedEvent says that an npc has begun to watch the body the player controls: its
// suspicion reached Tuning.Suspicion.WatchAt. It is announced once for each time an npc begins,
// and again if it calms and begins again.
type NpcAlertedEvent struct {
	Observer entity.Entity
	Subject  entity.Entity
}

// signal is one reason that the controlled body makes an npc that sees it suspicious: what it is
// doing that no scientist does, and how fast that raises suspicion. A feature that adds a reason
// adds a row of signals, and nothing else of the system.
type signal struct {
	// name is what the signal is called in a test and in a message.
	name string

	// shown returns true while the subject is doing it.
	shown func(ctx *World, subject entity.Entity) bool

	// perSecond returns the points it raises suspicion by in a second.
	perSecond func(t *SuspicionTuning) int64
}

// signals are the reasons there are, in the order they are worked out.
var signals = []signal{
	{
		name:      "running",
		shown:     isRunning,
		perSecond: func(t *SuspicionTuning) int64 { return t.RunningPerSecond },
	},
	{
		name:      "carrying a charge",
		shown:     isCarryingCharge,
		perSecond: func(t *SuspicionTuning) int64 { return t.ChargePerSecond },
	},
}

// isRunning returns true if a body is on its own feet and faster than a walk: not at the wheel of
// the rover, which goes faster than anyone runs, and not carried off by a burst of air.
func isRunning(ctx *World, subject entity.Entity) bool {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(subject)
	if !ok {
		return false
	}

	if _, driving := Driving(ctx, subject); driving || ctx.Swept(physicsComponent.Body.Position) {
		return false
	}

	return physicsComponent.Body.LinearVelocity.Len() > ctx.Tuning.Suspicion.RunningSpeed
}

// isCarryingCharge returns true if a body carries a charge, armed or not.
func isCarryingCharge(ctx *World, subject entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(subject)
	if !ok {
		return false
	}

	for _, item := range inventoryComponent.Carried() {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(item); ok && objectComponent.Kind == ObjectCharge {
			return true
		}
	}

	return false
}

// suspicionSystem raises and lowers the suspicion of each npc that is not infected, from what the
// controlled body does in its sight, and has it begin to watch and calm. It runs after the
// infection system and before the npcs, so that they see in the same update what the player did.
//
// It keeps no state of its own: the levels are on the components. The levels are integers, in
// thousandths of a point, so that the same updates give the same levels at any length of step, and
// there is no randomness, so the same scenario gives the same suspicions every time. The
// scientists are walked in the order of the collection.
type suspicionSystem struct {
	*World
}

func NewSuspicionSystem(ctx *World) system.System {
	return &suspicionSystem{World: ctx}
}

func (s *suspicionSystem) Process(elapsedMs int64) {
	subject, hasSubject := s.Controlled()

	// What the subject is doing is the same for each npc, so it is worked out once, and the
	// look through the walls is made only if it is doing something
	var rise int64
	if hasSubject && !s.Fallen(subject) {
		for _, signal := range signals {
			if signal.shown(s.World, subject) {
				rise += signal.perSecond(&s.Tuning.Suspicion)
			}
		}
	}

	for _, observer := range s.ScientistCollection.Entities() {
		component, ok := s.SuspicionComponentManager.GetComponent(observer)
		if !ok {
			continue
		}

		// An infected, fallen, or controlled body suspects nothing
		if (hasSubject && observer == subject) || s.Infected(observer) || s.Fallen(observer) {
			component.Level, component.Watching, component.Subject = 0, false, entity.Entity{}
			continue
		}

		witness := rise > 0 && s.Sees(observer, subject, s.Tuning.Suspicion.SightReach, s.Tuning.Suspicion.SightHalfAngle)
		if witness {
			component.Level = min(component.Level+rise*elapsedMs, SuspicionMax*thousandths)
		} else {
			component.Level = max(component.Level-s.Tuning.Suspicion.FallPerSecond*elapsedMs, 0)
		}

		s.watch(observer, component, subject, hasSubject)
	}
}

// watch has an npc begin to watch the subject when its level reaches WatchAt, and calm when it
// has fallen to CalmAt. A watcher watches whoever is controlled now.
func (s *suspicionSystem) watch(observer entity.Entity, component *SuspicionComponent, subject entity.Entity, hasSubject bool) {
	tuning := &s.Tuning.Suspicion

	switch {
	case !component.Watching && hasSubject && component.Level >= tuning.WatchAt*thousandths:
		component.Watching, component.Subject = true, subject
		s.NpcAlerted.Publish(NpcAlertedEvent{Observer: observer, Subject: subject})
	case component.Watching && component.Level <= tuning.CalmAt*thousandths:
		component.Watching, component.Subject = false, entity.Entity{}
	case component.Watching && hasSubject:
		component.Subject = subject
	}
}
