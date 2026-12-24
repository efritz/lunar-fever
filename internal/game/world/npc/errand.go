package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// ErrandState is how far an npc has got with an errand.
type ErrandState int

const (
	// ErrandNone is an npc that was never sent on an errand.
	ErrandNone ErrandState = iota

	// ErrandWalking is an npc on its way to the place of its errand, or to the thing it was told to
	// work at.
	ErrandWalking

	// ErrandStanding is an npc that has arrived (or whose work the world has answered), standing out
	// the dwell of its errand.
	ErrandStanding

	// ErrandDone is an errand that is over: the npc stood its dwell, or gave its walk up after
	// Tuning.Routines.GiveUpMs.
	ErrandDone

	// ErrandRefused is an errand to a place the npc cannot walk to, or work it cannot be told: it is
	// refused when it is given, and the npc is not moved.
	ErrandRefused

	// ErrandDropped is an errand that the npc let go before it was over: it became wary, began to
	// watch, was infected, or fell, or another order (a reaction, an answer, the console's send)
	// took it.
	ErrandDropped
)

// Errand is an order given to an npc from outside its routine that the routine waits out and then
// goes on from the step it was at (routineSystem). It lives on the PathfindingComponent, beside
// Work, and is kept by the movement system, so an npc that keeps no routine is sent on one alike.
type Errand struct {
	State ErrandState

	// Target is the point a walk is sent to, which the npc's target points at while the errand
	// has it, so that an npc sent elsewhere is told by the pointer. Work is true for an errand that
	// is work at a thing (TellOnErrand), which is followed by the npc's Work.
	Target math.Vector
	Work   bool

	// DwellMs is how long the npc stands once it has arrived, StoodMs how long it has stood, and
	// WalkedMs how long it has been on its way.
	DwellMs  int64
	StoodMs  int64
	WalkedMs int64

	// Face is true for an errand that stands where the npc is and turns it toward FaceAt
	// (FaceOnErrand), which AimErrand moves.
	Face   bool
	FaceAt math.Vector
}

// Active returns true for an errand that is not over: the npc is walking or standing it.
func (e Errand) Active() bool {
	return e.State.Active()
}

// Active returns true for the state of an errand that is not over.
func (s ErrandState) Active() bool {
	return s == ErrandWalking || s == ErrandStanding
}

// SendOnErrand sends an npc to a point, to stand there for dwellMs once it has arrived, as an
// errand: its routine, if it keeps one, waits until the errand is over and goes on at the step it was
// at. It replaces whatever order the npc had. It returns false, and the npc is not moved, for an
// entity that is no npc, a fallen or infected one, the body the player holds, and a point that the npc cannot walk to (the
// errand is then refused, ErrandRefused).
func SendOnErrand(ctx *world.World, npc entity.Entity, point math.Vector, dwellMs int64) bool {
	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok || !mayRunErrand(ctx, npc) {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return false
	}

	position := physicsComponent.Body.Position
	if !reachable(ctx, path, position, point) {
		path.Errand = Errand{State: ErrandRefused}
		return false
	}

	path.Work = Work{}
	path.Errand = Errand{State: ErrandWalking, Target: point, DwellMs: dwellMs}

	// A walk that is not made does not end, so an npc that is there already stands at once
	if position.Sub(point).Len() < ctx.Tuning.Steering.ArrivalRadius {
		path.Errand.State = ErrandStanding
		path.Target = nil

		return true
	}

	path.Target = &path.Errand.Target

	return true
}

// TellOnErrand is Tell as an errand: the npc is told to do an action at a thing, and stands dwellMs
// once the world has answered, whether it did it or refused, and its routine waits until then and goes
// on at the step it was at. It returns false, and changes nothing, where Tell would, and for a fallen
// or infected npc or the body the player holds; a thing out of reach is refused at once (ErrandRefused), and returns false.
func TellOnErrand(ctx *world.World, npc entity.Entity, target world.Interactable, action world.Action, dwellMs int64) bool {
	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok || !mayRunErrand(ctx, npc) {
		return false
	}

	if !tell(ctx, npc, target, Work{Target: target, Action: action, Errand: true}) {
		return false
	}

	if path.Work.State == WorkRefused {
		path.Errand = Errand{State: ErrandRefused}
		return false
	}

	path.Errand = Errand{State: ErrandWalking, Work: true, DwellMs: dwellMs}

	return true
}

// FaceOnErrand has an npc stand where it is for dwellMs, as an errand, turning toward a point at
// the steering's maximum turn rate: its routine waits until then and goes on at the step it was at.
// It replaces whatever order the npc had. It returns false, and changes nothing, where SendOnErrand
// would for the npc.
func FaceOnErrand(ctx *world.World, npc entity.Entity, point math.Vector, dwellMs int64) bool {
	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok || !mayRunErrand(ctx, npc) {
		return false
	}

	if path.Work.State == WorkWalking && path.Target != nil && *path.Target == path.Work.anchor {
		path.Target = nil
	}

	if path.Target == &path.Errand.Target {
		path.Target = nil
	}

	path.Work = Work{}
	path.Errand = Errand{State: ErrandStanding, DwellMs: dwellMs, Face: true, FaceAt: point}

	return true
}

// AimErrand turns the face of an npc's errand to another point, so that it follows what it faces as
// that moves. It returns false, and changes nothing, for an npc that is not facing on an errand.
func AimErrand(ctx *world.World, npc entity.Entity, point math.Vector) bool {
	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok || !path.Errand.Active() || !path.Errand.Face {
		return false
	}

	path.Errand.FaceAt = point

	return true
}

// mayRunErrand returns true for an npc that may be sent on an errand: one that is up, not infected,
// and not the body the player holds.
func mayRunErrand(ctx *world.World, npc entity.Entity) bool {
	if controlled, ok := ctx.Controlled(); ok && controlled == npc {
		return false
	}

	return !ctx.Fallen(npc) && !ctx.Infected(npc)
}

// ErrandOf returns how far an npc has got with the last errand it was sent on, which is ErrandNone
// for an entity that is no npc.
func ErrandOf(ctx *world.World, npc entity.Entity) ErrandState {
	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok {
		return ErrandNone
	}

	return path.Errand.State
}

// reachable returns true if an npc at a position can walk to a point: the point is on the mesh, or
// within ArrivalRadius of it, and there is a way there through the doors it may go through.
func reachable(ctx *world.World, path *PathfindingComponent, position, point math.Vector) bool {
	closest, ok := ctx.Mesh().ClosestPoint(point)
	if !ok || closest.Sub(point).Len() >= ctx.Tuning.Steering.ArrivalRadius {
		return false
	}

	s := &npcMovementSystem{World: ctx}
	s.unlocked = func(node int) bool { return !ctx.NodeLocked(node) }

	_, _, ok = ctx.Mesh().PlanWhere(position, point, nil, s.entering(path, position))

	return ok
}

// errand carries an npc's errand a step further, once the npc has moved and worked in an update.
func (s *npcMovementSystem) errand(npc entity.Entity, path *PathfindingComponent, elapsedMs int64) {
	errand := &path.Errand
	if !errand.Active() {
		return
	}

	if s.dropsErrand(npc) || s.takenFromErrand(path) {
		dropErrand(path)
		return
	}

	if errand.State == ErrandWalking {
		errand.WalkedMs += elapsedMs
		if !s.arrived(path) {
			if errand.WalkedMs >= s.Tuning.Routines.GiveUpMs {
				letGoOfErrand(path)
				errand.State = ErrandDone
			}

			return
		}

		errand.State = ErrandStanding
	}

	if errand.Face {
		s.faceErrand(npc, errand, elapsedMs)
	}

	errand.StoodMs += elapsedMs
	if errand.StoodMs >= errand.DwellMs {
		errand.State = ErrandDone
	}
}

// faceErrand turns an npc that stands on its errand toward the point it faces, no faster than the
// steering's maximum turn rate, as a watcher turns.
func (s *npcMovementSystem) faceErrand(npc entity.Entity, errand *Errand, elapsedMs int64) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return
	}

	body := physicsComponent.Body
	toward := errand.FaceAt.Sub(body.Position)
	if toward.Len() <= 0.0001 {
		return
	}

	maxDelta := s.Tuning.Steering.MaxTurnRate * float32(elapsedMs) / 1000
	delta := math.Clamp(math.ShortestAngleDiff(body.Orient, walking.Facing(toward)), -maxDelta, maxDelta)

	if turned := math.NormalizeAngle(body.Orient + delta); body.Orient != turned {
		body.SetOrient(turned)
	}
}

// dropsErrand returns true for an npc that lets its errand go whatever it is: one that has fallen, is
// infected, is wary or watching, or answers an alarm.
func (s *npcMovementSystem) dropsErrand(npc entity.Entity) bool {
	if s.Fallen(npc) || s.Infected(npc) {
		return true
	}

	if suspicion, ok := s.SuspicionComponentManager.GetComponent(npc); ok && (suspicion.Wary || suspicion.Watching) {
		return true
	}

	_, answering := s.AnswerComponentManager.GetComponent(npc)

	return answering
}

// takenFromErrand returns true for an npc that another order has taken from its errand: it has a
// target that is not the errand's, or, for work, the work it was told is not the errand's.
func (s *npcMovementSystem) takenFromErrand(path *PathfindingComponent) bool {
	errand := &path.Errand

	if !errand.Work || errand.State == ErrandStanding {
		return path.Target != nil && path.Target != &errand.Target
	}

	return !path.Work.Errand || path.Work.State == WorkNone
}

// arrived returns true for an errand whose walk is over: the npc has no target (it arrived, or the
// movement system gave the walk up), or the world has answered the work it was told.
func (s *npcMovementSystem) arrived(path *PathfindingComponent) bool {
	if path.Errand.Work {
		return path.Work.State == WorkDone || path.Work.State == WorkRefused
	}

	return path.Target == nil
}

// dropErrand lets an errand go before it is over, and the walk or the work of it, if it is still the
// npc's.
func dropErrand(path *PathfindingComponent) {
	letGoOfErrand(path)
	path.Errand.State = ErrandDropped
}

// letGoOfErrand takes from an npc the walk or the work of its errand, while it is still the npc's.
func letGoOfErrand(path *PathfindingComponent) {
	errand := &path.Errand

	if path.Target == &errand.Target {
		path.Target = nil
	}

	if errand.Work && path.Work.Errand && path.Work.State == WorkWalking {
		if path.Target != nil && *path.Target == path.Work.anchor {
			path.Target = nil
		}

		path.Work = Work{}
	}
}
