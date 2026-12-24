package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// WorkState is how far an npc has got with the action it was told to do at a thing.
type WorkState int

const (
	// WorkNone is an npc that was not told to work at anything, or whose order was
	// replaced by a new place to go.
	WorkNone WorkState = iota

	// WorkWalking is an npc on its way to the thing, or waiting to stand still beside it.
	WorkWalking

	// WorkDone is an npc whose action the world did.
	WorkDone

	// WorkRefused is an npc whose action the world refused, or that could not get within
	// reach of the thing to ask. It does not try again.
	WorkRefused
)

// Work is the action an npc was told to do at a thing, and what became of it. It lives on
// the PathfindingComponent, and an npc is told afresh (Tell) to do another.
type Work struct {
	State  WorkState
	Target world.Interactable
	Action world.Action

	// Chosen is true for an order that names the slot of a locker (TellAtSlot), which is Slot,
	// and for Put in the object to put there, which is Object. Without it, Put in and Take out
	// act on the first slot that fits.
	Chosen bool
	Slot   int
	Object entity.Entity

	// Errand is true for work that was told as an errand (TellOnErrand), which the routine waits out
	// and does not take as the work of its own step.
	Errand bool

	// anchor is the place the npc walks to, so that it can tell that it has been sent
	// elsewhere since.
	anchor math.Vector

	// waitedMs is how long the order has been WorkWalking, which ends at the work timeout of
	// the tuning.
	waitedMs int64
}

// Tell tells an npc to walk to a thing, stand still, and ask the world once to have it do an
// action there, replacing whatever it was doing. What it can be told is limited to Open and
// Close at the switch of a doorway, Put in and Take out at a receiving locker (at the first
// slot that fits, or at the one that TellAtSlot names), Look up at a terminal, Raise alarm at an alarm, Load at a crate, and Unload at a rover. It returns false, and changes nothing, for any other, and for an entity that is
// no npc. If the thing is out of reach of every place the npc can walk to, the order is
// refused without a walk.
func Tell(ctx *world.World, npc entity.Entity, target world.Interactable, action world.Action) bool {
	return tell(ctx, npc, target, Work{Target: target, Action: action})
}

// TellAtSlot is Tell for Put in and Take out at a receiving locker, at the slot that is named:
// Put in puts the object, which the npc is to carry when it gets there, in that slot, and Take
// out takes out what that slot holds (object is not asked). It returns false, and changes
// nothing, for any other action or kind of thing. The world refuses the order when it asks, as
// for any order, if the slot is not empty (or not filled) by then.
func TellAtSlot(ctx *world.World, npc entity.Entity, target world.Interactable, action world.Action, slot int, object entity.Entity) bool {
	if target.Kind != world.InteractableLocker {
		return false
	}

	return tell(ctx, npc, target, Work{Target: target, Action: action, Chosen: true, Slot: slot, Object: object})
}

func tell(ctx *world.World, npc entity.Entity, target world.Interactable, order Work) bool {
	action := order.Action
	if !tellable(target.Kind, action) {
		return false
	}

	path, ok := NewComponents(ctx).GetComponent(npc)
	if !ok {
		return false
	}

	order.State = WorkWalking
	path.Work = order

	place := standingPlace(ctx, npc, target)
	anchor, ok := ctx.Mesh().ClosestPoint(place)
	if !ok || anchor.Sub(place).Len() >= ctx.Tuning.Body.InteractionReach {
		path.Work.State = WorkRefused
		path.Target = nil
		return true
	}

	path.Work.anchor = anchor

	// A walk that is not made does not end, and a target under the npc's feet would be held for
	// the whole of the work timeout: an npc that is there already asks at once
	if body, ok := ctx.PhysicsComponentManager.GetComponent(npc); ok && body.Body.Position.Sub(anchor).Len() < ctx.Tuning.Steering.ArrivalRadius {
		path.Target = nil
		return true
	}

	path.Target = &anchor

	return true
}

// standingPlace returns the point an npc walks to, to work at a thing: the middle of it, but for
// a rover, which it stands beside (world.RoverWorkingSpot), and for a crate, which an npc would push along the floor in front of it on its way to the middle, and
// which it would not be the nearest thing to if it stood between the crate and a rover. The npc
// stands off a crate, on the side of it that is away from the nearest rover, or from where the
// npc is when there is none.
func standingPlace(ctx *world.World, npc entity.Entity, target world.Interactable) math.Vector {
	if target.Kind == world.InteractableRover {
		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(npc); ok {
			return world.RoverWorkingSpot(ctx, target.Entity, physicsComponent.Body.Position)
		}
	}

	if target.Kind != world.InteractableObject {
		return target.Position
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
	if !ok || objectComponent.Kind.Size() != world.SizeLarge {
		return target.Position
	}

	from, ok := nearestRoverPosition(ctx, target.Position)
	if !ok {
		physicsComponent, bodied := ctx.PhysicsComponentManager.GetComponent(npc)
		if !bodied {
			return target.Position
		}
		from = physicsComponent.Body.Position
	}

	away := target.Position.Sub(from)
	if away.Len() == 0 {
		away = math.Vector{X: -1}
	}

	return target.Position.Add(away.Normalize().Muls(objectComponent.Kind.HalfSize() + constants.AgentRadius + standOff))
}

// nearestRoverPosition returns where the rover nearest a point is, the first of the collection
// when two are as near.
func nearestRoverPosition(ctx *world.World, point math.Vector) (math.Vector, bool) {
	var (
		nearest math.Vector
		best    float32
		found   bool
	)

	for _, rover := range ctx.RoverCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.Position.Sub(point).Len(); !found || distance < best {
			nearest, best, found = physicsComponent.Body.Position, distance, true
		}
	}

	return nearest, found
}

// standOff is the room an npc leaves between itself and a crate it stands at.
const standOff = float32(6)

// tellable returns true if an npc can be told to do an action at a kind of thing.
func tellable(kind world.InteractableKind, action world.Action) bool {
	switch kind {
	case world.InteractableSwitch:
		return action == world.ActionOpenDoor || action == world.ActionCloseDoor
	case world.InteractableLocker:
		return action == world.ActionStow || action == world.ActionRetrieve || action == world.ActionPutOn
	case world.InteractableTerminal:
		return action == world.ActionLookUp
	case world.InteractableAlarm:
		return action == world.ActionRaiseAlarm
	case world.InteractableObject:
		return action == world.ActionLoad
	case world.InteractableRover:
		return action == world.ActionUnload
	default:
		return false
	}
}

// work carries an npc's order a step further, once the npc has moved in an update. An npc
// that has stopped where it was sent, and is standing within reach of the thing, asks the world
// to do the action, once, and keeps the answer. One that has stopped out of reach, since
// another npc stands where it was to go, walks to the place again, and so waits its turn. An
// order that has not been answered within the work timeout of the tuning is refused.
func (s *npcMovementSystem) work(npc entity.Entity, path *PathfindingComponent, elapsedMs int64) {
	if path.Work.State != WorkWalking {
		return
	}

	path.Work.waitedMs += elapsedMs
	timedOut := path.Work.waitedMs >= s.Tuning.Patience.WorkTimeoutMs

	// Sent somewhere else since: the order is no longer the npc's
	if path.Target != nil {
		switch {
		case *path.Target != path.Work.anchor:
			path.Work = Work{}
			return
		case timedOut:
			path.Work.State = WorkRefused
			path.Target = nil
			return
		}

		// Stopped within reach of the thing, short of the place, which another that has done its
		// work may never leave, or has been given another to stand at: it does not wait for the place
		if !s.standingWithin(npc, path) {
			return
		}
		path.Target = nil
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return
	}

	if s.Fallen(npc) {
		path.Work.State = WorkRefused
		return
	}

	// Still coming to rest after the last step of the walk
	if physicsComponent.Body.LinearVelocity.Len() >= world.StandingSpeed {
		return
	}

	// Stopped short of the thing, by another npc at the place it was to stand at: it goes to
	// the place again, which is a different one once the other has left
	if !timedOut && !world.InReachOf(s.World, npc, path.Work.Target) {
		target := path.Work.anchor
		path.Target = &target
		return
	}

	path.Work.State = WorkRefused

	done := false
	if path.Work.Chosen {
		done = world.InteractAtSlot(s.World, npc, path.Work.Target, path.Work.Action, path.Work.Slot, path.Work.Object)
	} else {
		done = world.Interact(s.World, npc, path.Work.Target, path.Work.Action)
	}

	if done {
		path.Work.State = WorkDone
	}
}

// standingWithin returns true if an npc is standing still within reach of the thing it was told
// to work at.
func (s *npcMovementSystem) standingWithin(npc entity.Entity, path *PathfindingComponent) bool {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok || physicsComponent.Body.LinearVelocity.Len() >= world.StandingSpeed {
		return false
	}

	return world.InReachOf(s.World, npc, path.Work.Target)
}
