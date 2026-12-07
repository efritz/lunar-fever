package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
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

	// anchor is the place the npc walks to, so that it can tell that it has been sent
	// elsewhere since.
	anchor math.Vector
}

// Tell tells an npc to walk to a thing, stand still, and ask the world once to have it do an
// action there, replacing whatever it was doing. What it can be told is limited to Open and
// Close at the switch of a doorway, Put in and Take out at a receiving locker (at the first
// slot that fits, or at the one that TellAtSlot names), and Look up at a terminal. It returns false, and changes nothing, for any other, and for an entity that is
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

	anchor, ok := ctx.Mesh().ClosestPoint(target.Position)
	if !ok || anchor.Sub(target.Position).Len() >= ctx.Tuning.Body.InteractionReach {
		path.Work.State = WorkRefused
		path.Target = nil
		return true
	}

	path.Work.anchor = anchor
	path.Target = &anchor

	return true
}

// tellable returns true if an npc can be told to do an action at a kind of thing.
func tellable(kind world.InteractableKind, action world.Action) bool {
	switch kind {
	case world.InteractableSwitch:
		return action == world.ActionOpenDoor || action == world.ActionCloseDoor
	case world.InteractableLocker:
		return action == world.ActionStow || action == world.ActionRetrieve
	case world.InteractableTerminal:
		return action == world.ActionLookUp
	default:
		return false
	}
}

// work carries an npc's order a step further, once the npc has moved in an update. An npc
// that has stopped where it was sent, and is standing, asks the world to do the action,
// once, and keeps the answer.
func (s *npcMovementSystem) work(npc entity.Entity, path *PathfindingComponent) {
	if path.Work.State != WorkWalking {
		return
	}

	// Sent somewhere else since: the order is no longer the npc's
	if path.Target != nil {
		if *path.Target != path.Work.anchor {
			path.Work = Work{}
		}
		return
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
