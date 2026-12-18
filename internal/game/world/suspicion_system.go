package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// Cause is why an npc's suspicion rose: the signal that raised it the most in the update that took it
// to WaryAt or WatchAt, or the floor that primed it. Whether a wary npc of a cause saw something itself,
// and so may raise an alarm, is the npcs' table of reportable causes (npc/reaction.go).
type Cause int

const (
	// CauseNone is a suspicion that was set and not raised by anything the npc saw (the console's
	// suspect).
	CauseNone Cause = iota

	// CauseRunning is a body that ran, CauseCharge one that carried a charge, CauseInfecting
	// one that was seen to infect someone, and CauseOutOfPlace one that was where its role does not
	// go.
	CauseRunning
	CauseCharge
	CauseInfecting
	CauseOutOfPlace

	// CauseAlarm is an npc primed by answering an alarm (AnswerAt): it was told that something is
	// wrong, and saw nothing of it.
	CauseAlarm

	// causeEnd is one past the last cause, so that Causes lists every one.
	causeEnd
)

// Causes returns every cause, in order.
func Causes() []Cause {
	causes := make([]Cause, 0, causeEnd)
	for cause := CauseNone; cause < causeEnd; cause++ {
		causes = append(causes, cause)
	}

	return causes
}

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
	{
		name:      "out of place",
		shown:     isOutOfPlace,
		perSecond: func(t *SuspicionTuning) int64 { return t.OutOfPlacePerSecond },
		cause:     CauseOutOfPlace,
	},
}

// isOutOfPlace returns true if a body is in a room that the role its badge names does not go to now:
// none of the stops of the loop that the role's routine holds at this time of the clock is in it. It
// is read from what any npc can know (the badge, the clock, and the room) and not from where the body
// is in its own loop, so a badge that is not the body's own is read as the body's role. A body with no
// badge, or of a role that keeps no routine (the scientist's), is out of place nowhere.
func isOutOfPlace(ctx *World, subject entity.Entity) bool {
	role, ok := RoleOf(ctx, subject)
	if !ok {
		return false
	}

	routine, ok := ctx.RoutineOf(role)
	if !ok {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(subject)
	if !ok {
		return false
	}

	room := ctx.Rooms.AtPoint(physicsComponent.Body.Position)
	for _, step := range routine.LoopAt(ctx.Clock()) {
		if room != rooms.Outside && ctx.Rooms.At(step.Stop.Tile.Row, step.Stop.Tile.Col) == room {
			return false
		}
	}

	return true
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

	// watchers are the npcs that were watching at the start of the update, which the others are
	// made wary by: what one makes of another is of the levels the update began with, and not of
	// who was walked first. Kept so that gathering them allocates nothing.
	watchers []entity.Entity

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

	s.gatherWatchers(hasSubject)

	for _, observer := range s.ScientistCollection.Entities() {
		component, ok := s.SuspicionComponentManager.GetComponent(observer)
		if !ok {
			continue
		}

		// An infected, fallen, or controlled body suspects nothing
		if (hasSubject && observer == subject) || s.Infected(observer) || s.Fallen(observer) {
			component.Level, component.Watching, component.Subject, component.Wary = 0, false, entity.Entity{}, false
			continue
		}

		rise, cause := s.riseFor(observer)

		// A level below the floor the npc has now is raised to it, before it sees anything
		floor, floorCause := s.floorOf(observer)
		primed := component.Level < floor
		if primed {
			component.Level = floor
		}

		// An npc does one thing in an update, the first that applies: it rises by what it sees the
		// subject do, or it rises by spread from a watcher it sees, or it falls, no lower than its
		// floor
		cone := s.coneOf(observer, component)
		witness := rise > 0 && s.Sees(observer, subject, s.Tuning.Suspicion.SightReach, cone)
		switch {
		case witness:
			component.Level = min(component.Level+rise*elapsedMs, SuspicionMax*thousandths)
		case !component.Watching && s.spreadTo(observer, component, cone, elapsedMs):
			cause = CauseNone
		default:
			component.Level = max(component.Level-s.Tuning.Suspicion.FallPerSecond*elapsedMs, floor)
			cause = CauseNone
		}

		// What primed it is why it rose, unless it saw something itself
		if primed && cause == CauseNone {
			cause = floorCause
		}

		s.watch(observer, component, subject, hasSubject, cause)
	}
}

// floorOf returns the level, in thousandths of a point, below which an npc's suspicion does not fall
// now, and the cause it is primed with when it is raised to it: the highest of the floors it has, and
// none (0) for an npc with none. A floor holds the fall only. A feature that adds a kind of floor adds
// a line here.
func (s *suspicionSystem) floorOf(observer entity.Entity) (int64, Cause) {
	var (
		floor int64
		cause = CauseNone
	)

	// An npc that answers an alarm is wary until its answer ends
	if _, answering := s.AnswerComponentManager.GetComponent(observer); answering {
		if level := s.Tuning.Suspicion.AnswerAt * thousandths; level > floor {
			floor, cause = level, CauseAlarm
		}
	}

	return floor, cause
}

// coneOf returns the half angle an npc sees in, by the level it has at the start of the update: the
// wider one of a wary npc, or the ordinary one of a calm npc. An answerer that is looking at its alarm
// sees all round, a half turn to either side, whichever way it faces.
func (s *suspicionSystem) coneOf(observer entity.Entity, component *SuspicionComponent) float32 {
	if answer, ok := s.AnswerComponentManager.GetComponent(observer); ok && answer.Phase == AnswerLooking {
		return stdmath.Pi
	}

	if component.Level >= s.Tuning.Suspicion.WaryAt*thousandths {
		return s.Tuning.Suspicion.WarySightHalfAngle
	}

	return s.Tuning.Suspicion.SightHalfAngle
}

// gatherWatchers notes the npcs that are watching, and are up and not infected, at the start of an
// update. With no body to watch there is none: they fall.
func (s *suspicionSystem) gatherWatchers(hasSubject bool) {
	s.watchers = s.watchers[:0]
	if !hasSubject {
		return
	}

	for _, e := range s.ScientistCollection.Entities() {
		if component, ok := s.SuspicionComponentManager.GetComponent(e); ok && component.Watching && !s.Fallen(e) && !s.Infected(e) {
			s.watchers = append(s.watchers, e)
		}
	}
}

// spreadTo makes an npc that is not watching wary of the watchers it sees, and returns true if one is
// in its sight, which keeps it from falling. The most that any one raises it by is what it gains:
// SpreadPerSecond, and CoworkerFactor times that for one with its own role, which is seen from further
// off. Spread raises a level to SpreadCap and no higher, and holds a level that is there already.
func (s *suspicionSystem) spreadTo(observer entity.Entity, component *SuspicionComponent, cone float32, elapsedMs int64) bool {
	if len(s.watchers) == 0 {
		return false
	}

	tuning := &s.Tuning.Suspicion
	observerBody, ok := s.PhysicsComponentManager.GetComponent(observer)
	if !ok {
		return false
	}

	observerRole, hasRole := RoleOf(s.World, observer)

	var rate int64
	for _, watcher := range s.watchers {
		if watcher == observer {
			continue
		}

		reach, perSecond := tuning.SpreadReach, tuning.SpreadPerSecond
		if watcherRole, ok := RoleOf(s.World, watcher); ok && hasRole && watcherRole == observerRole {
			reach, perSecond = tuning.CoworkerReach, tuning.SpreadPerSecond*tuning.CoworkerFactor
		}

		if perSecond <= rate {
			continue
		}

		// Cheaper than the look through the walls, which is only made for one near enough
		watcherBody, ok := s.PhysicsComponentManager.GetComponent(watcher)
		if !ok || watcherBody.Body.Position.Sub(observerBody.Body.Position).Len() > reach {
			continue
		}

		if s.Sees(observer, watcher, reach, cone) {
			rate = perSecond
		}
	}

	if rate == 0 {
		return false
	}

	if ceiling := tuning.SpreadCap * thousandths; component.Level < ceiling {
		component.Level = min(component.Level+rate*elapsedMs, ceiling)
	}

	return true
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

// watch has an npc become wary when its level reaches WaryAt from nothing, and no longer wary once it
// has fallen to nothing again, and begin to watch the subject when its level reaches WatchAt, and calm
// when it has fallen to CalmAt. A watcher watches whoever is controlled now.
func (s *suspicionSystem) watch(observer entity.Entity, component *SuspicionComponent, subject entity.Entity, hasSubject bool, cause Cause) {
	tuning := &s.Tuning.Suspicion

	switch {
	case !component.Wary && hasSubject && component.Level >= tuning.WaryAt*thousandths:
		component.Wary = true
		s.NpcWary.Publish(NpcWaryEvent{Observer: observer, Subject: subject, Cause: cause})
	case component.Wary && component.Level == 0:
		component.Wary = false
	}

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
