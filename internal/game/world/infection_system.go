package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// InfectionReach is how near the middle of the controlled body the middle of a scientist has
// to be to be infected by it, from the moment it begins to the moment it is done: a tile and a half.
const InfectionReach = float32(constants.TileSize * 3 / 2)

// InfectionStartedEvent says that the controlled body has begun to infect a scientist. It is
// announced when the body has a target it did not have an update ago, and again if the target
// changes: one that goes out of reach is let go, and is infected from the start if it is begun on
// again.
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

// infectable returns true if a target could be infected by a source from where they are: the
// target is one that CanInfect, is not sealed in a suit or in the rover, is not the source, and is within
// InfectionReach of it, with no wall, shut door, or fixture between the two middles
// (ClearBetween).
func (w *World) infectable(source, target entity.Entity) bool {
	if source == target || !CanInfect(w, target) || Sealed(w, target) {
		return false
	}

	// The body of a scientist in the rover collides with nothing, and is not reached
	if _, driving := Driving(w, target); driving {
		return false
	}

	sourceBody, ok := w.PhysicsComponentManager.GetComponent(source)
	if !ok {
		return false
	}

	targetBody, ok := w.PhysicsComponentManager.GetComponent(target)
	if !ok {
		return false
	}

	if targetBody.Body.Position.Sub(sourceBody.Body.Position).Len() > InfectionReach {
		return false
	}

	return w.ClearBetween(source, target, sourceBody.Body.Position, targetBody.Body.Position)
}

// canInfectAtAll returns true if a scientist is one that infects: it is the body the player
// controls, is infected, has not fallen, is not sealed in a suit, and is not at the wheel of the rover.
func canInfectAtAll(ctx *World, scientist entity.Entity) bool {
	controlled, ok := ctx.Controlled()
	if !ok || scientist != controlled || !ctx.Infected(scientist) || ctx.Fallen(scientist) || Sealed(ctx, scientist) {
		return false
	}

	_, driving := Driving(ctx, scientist)
	return !driving
}

// CanStartInfection returns true if a scientist can begin to infect another: they are the body the
// player controls, infected, up, not sealed, and not at the wheel, and the other could be infected from
// where they stand (the same rule that keeps it going, infectable). This is where a friction on
// infecting is asked for.
func CanStartInfection(ctx *World, scientist, target entity.Entity) bool {
	return canInfectAtAll(ctx, scientist) && ctx.infectable(scientist, target)
}

// StartInfection has a scientist begin to infect another, which the infection system then carries on
// with for Tuning.Body.InfectionMs of the time the updates are told, for as long as the other stays
// in reach with nothing between them. Nobody is infected by being near: this is what begins it. It
// returns false, and does nothing, if they cannot (CanStartInfection). Begun on the one that is being
// infected already, it does nothing more; on another, the time spent on the first is lost.
func StartInfection(ctx *World, scientist, target entity.Entity) bool {
	if !CanStartInfection(ctx, scientist, target) {
		return false
	}

	ctx.infectionTarget, ctx.infectionChosen = target, true

	return true
}

// infectionSystem infects the scientist that the controlled body has begun to infect (StartInfection),
// when it has been kept within reach of them for Tuning.Body.InfectionMs. It runs after the
// controllers and before the npcs, so that it sees where the update has left everyone.
// The time is the time each update is told, so the result is the same at any rate.
type infectionSystem struct {
	*World
}

func NewInfectionSystem(ctx *World) system.System {
	return &infectionSystem{World: ctx}
}

func (s *infectionSystem) Process(elapsedMs int64) {
	source, ok := s.Controlled()
	if !ok || !canInfectAtAll(s.World, source) {
		s.infectingNow, s.infectionChosen = false, false
		return
	}

	// Nobody is infected that was not asked for, and the one that was is let go the moment they are
	// out of reach, behind a wall, or fallen
	target := s.infectionTarget
	if !s.infectionChosen || !s.infectable(source, target) {
		s.infectingNow, s.infectionChosen = false, false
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

	s.infectingNow, s.infectionChosen = false, false
	if Infect(s.World, target) {
		s.InfectionCompleted.Publish(InfectionCompletedEvent{Source: source, Target: target})
	}
}
