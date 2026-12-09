package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// Cause is what an npc saw that made it begin to watch: the signal that raised its suspicion the
// most in the update that took it to WatchAt. A later feature asks which: the answer of an alarm to a
// body that was seen infecting is not that of one that was seen running.
type Cause int

const (
	// CauseNone is a suspicion that was set and not raised by anything the npc saw (the console's
	// suspect).
	CauseNone Cause = iota

	// CauseRunning is a body that ran, CauseCharge one that carried a charge, and CauseInfecting
	// one that was seen to infect someone.
	CauseRunning
	CauseCharge
	CauseInfecting
)

// NpcAlertedEvent says that an npc has begun to watch the body the player controls: its
// suspicion reached Tuning.Suspicion.WatchAt, for the Cause. It is announced once for each time an
// npc begins, and again if it calms and begins again.
type NpcAlertedEvent struct {
	Observer entity.Entity
	Subject  entity.Entity
	Cause    Cause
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

	// cause is what an npc is alerted for when this raised its suspicion the most.
	cause Cause

	// exempt returns true for an observer that the signal does not raise suspicion in, which is
	// nil for a signal that raises it in every witness. The target of an infection is not alarmed by
	// it: it is being infected, and an infected npc is no observer from then on.
	exempt func(ctx *World, observer entity.Entity) bool
}

// signals are the reasons there are, in the order they are worked out.
var signals = []signal{
	{
		name:      "running",
		shown:     isRunning,
		perSecond: func(t *SuspicionTuning) int64 { return t.RunningPerSecond },
		cause:     CauseRunning,
	},
	{
		name:      "carrying a charge",
		shown:     isCarryingCharge,
		perSecond: func(t *SuspicionTuning) int64 { return t.ChargePerSecond },
		cause:     CauseCharge,
	},
	{
		name:      "infecting",
		shown:     isInfecting,
		perSecond: func(t *SuspicionTuning) int64 { return t.InfectingPerSecond },
		cause:     CauseInfecting,
		exempt:    isInfectionTarget,
	},
}

// isInfecting returns true while the subject is infecting someone: the infection that is under way
// is the subject's (World.Infecting).
func isInfecting(ctx *World, subject entity.Entity) bool {
	infecting, ok := ctx.Infecting()
	return ok && infecting.Source == subject
}

// isInfectionTarget returns true for the scientist that is being infected.
func isInfectionTarget(ctx *World, observer entity.Entity) bool {
	infecting, ok := ctx.Infecting()
	return ok && infecting.Target == observer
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

	// shown is the signals that the subject is showing in the update, by their place in the table,
	// kept so that working them out allocates nothing.
	shown []int
}

func NewSuspicionSystem(ctx *World) system.System {
	return &suspicionSystem{World: ctx}
}

func (s *suspicionSystem) Process(elapsedMs int64) {
	subject, hasSubject := s.Controlled()

	// What the subject is doing is the same for each npc, so it is worked out once, and the
	// look through the walls is made only if it is doing something
	s.shown = s.shown[:0]
	if hasSubject && !s.Fallen(subject) {
		for i, signal := range signals {
			if signal.shown(s.World, subject) {
				s.shown = append(s.shown, i)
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

		rise, cause := s.riseFor(observer)

		witness := rise > 0 && s.Sees(observer, subject, s.Tuning.Suspicion.SightReach, s.Tuning.Suspicion.SightHalfAngle)
		if witness {
			component.Level = min(component.Level+rise*elapsedMs, SuspicionMax*thousandths)
		} else {
			component.Level = max(component.Level-s.Tuning.Suspicion.FallPerSecond*elapsedMs, 0)
			cause = CauseNone
		}

		s.watch(observer, component, subject, hasSubject, cause)
	}
}

// riseFor returns the points a second that what the subject shows raises the suspicion of an
// observer by, if it sees it, and which signal raised it the most (the first of those that tie).
func (s *suspicionSystem) riseFor(observer entity.Entity) (int64, Cause) {
	var (
		rise, most int64
		cause      Cause
	)

	for _, i := range s.shown {
		signal := signals[i]
		if signal.exempt != nil && signal.exempt(s.World, observer) {
			continue
		}

		rate := signal.perSecond(&s.Tuning.Suspicion)
		rise += rate
		if rate > most {
			most, cause = rate, signal.cause
		}
	}

	return rise, cause
}

// watch has an npc begin to watch the subject when its level reaches WatchAt, and calm when it
// has fallen to CalmAt. A watcher watches whoever is controlled now.
func (s *suspicionSystem) watch(observer entity.Entity, component *SuspicionComponent, subject entity.Entity, hasSubject bool, cause Cause) {
	tuning := &s.Tuning.Suspicion

	switch {
	case !component.Watching && hasSubject && component.Level >= tuning.WatchAt*thousandths:
		component.Watching, component.Subject = true, subject
		s.NpcAlerted.Publish(NpcAlertedEvent{Observer: observer, Subject: subject, Cause: cause})
	case component.Watching && component.Level <= tuning.CalmAt*thousandths:
		component.Watching, component.Subject = false, entity.Entity{}
	case component.Watching && hasSubject:
		component.Subject = subject
	}
}
