package npc

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// doorOrder is the doorway of air lock doors that an npc has chosen `Open` at, and has yet to
// choose `Close` at.
type doorOrder struct {
	// Doorway is the first door of the doorway.
	Doorway maps.EdgeRef

	// Opened is true from the npc's choosing `Open` until it has shut the doorway behind it,
	// or finds that someone else has.
	Opened bool
}

// door carries an npc through the doorways of air lock doors that are in its way, whether their
// air lock is one still or a breach has ended it, once the npc has moved in an update. Air lock
// doors open for whoever chooses `Open` at them, and an npc chooses as the player does: it asks for the doorway ahead of it while that is shut
// and nobody has asked for it, so that it opens as the npc comes up to it; and asks for it to be
// shut once the npc is on its way somewhere else, which a doorway left open would keep the
// other of its chamber from opening for good. A door that is open already it walks
// through, and one that shuts in front of it it asks for again. A refusal is asked again at
// the next update, which is how it waits for the other door of the chamber to shut.
func (s *npcMovementSystem) door(npc entity.Entity, path *PathfindingComponent) {
	if !s.AnyAirLockDoor() {
		path.door = doorOrder{}
		return
	}

	if s.Fallen(npc) {
		return
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return
	}

	ahead, heading := s.doorwayAhead(npc, path)

	if path.door.Opened {
		if !s.DoorHeld(path.door.Doorway) {
			path.door = doorOrder{}
		} else if !heading || ahead != path.door.Doorway {
			s.askDoorway(npc, path.door.Doorway, world.ActionCloseDoor, &path.door, false)
			return
		}
	}

	if !heading || s.DoorHeld(ahead) {
		return
	}

	// The npc is not in reach of a door until it has come up to it
	if center, ok := s.DoorwayCenter(ahead); !ok || center.Sub(physicsComponent.Body.Position).Len() > s.Tuning.Body.InteractionReach+doorwayHalfWidthMargin {
		return
	}

	// Where the air of the chamber is not that of its side, the first choice is to bring it to
	// it, and the npc asks for the door again once that is done, and while it is grey.
	action := s.AirLockFirstAction(ahead)
	s.askDoorway(npc, ahead, action, &path.door, action == world.ActionOpenDoor)
}

// doorwayHalfWidthMargin is how much farther than its reach from the middle of a doorway an
// npc may be and still be in reach of one of its doors, which are beside the middle for a
// doorway that is more than one door wide.
const doorwayHalfWidthMargin = float32(96)

// askDoorway has the npc choose an action at a doorway, if it is the thing that the npc is in
// reach of, and keeps the doorway on its order if the world did what was asked and it was
// to open it. An npc that is asking for a doorway it has gone away from drops it.
func (s *npcMovementSystem) askDoorway(npc entity.Entity, doorway maps.EdgeRef, action world.Action, order *doorOrder, opening bool) {
	target, ok := world.InteractableInReachOf(s.World, npc)
	if !ok || target.Kind != world.InteractableDoorway || target.Edge != doorway {
		if !opening {
			// Out of reach of a doorway it opened, which it can no longer shut
			if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc); ok {
				if center, ok := s.DoorwayCenter(doorway); !ok || center.Sub(physicsComponent.Body.Position).Len() > 2*s.Tuning.Body.InteractionReach+doorwayHalfWidthMargin {
					*order = doorOrder{}
				}
			}
		}
		return
	}

	if !world.Interact(s.World, npc, target, action) {
		return
	}

	if opening {
		*order = doorOrder{Doorway: doorway, Opened: true}
	} else {
		*order = doorOrder{}
	}
}

// doorwayAhead returns the doorway of air lock doors that the way the npc was last given goes
// through next, if the next doorway on it is one: the first door of it. The flag is false for
// an npc with no way, and when the next doorway is no air lock door.
func (s *npcMovementSystem) doorwayAhead(npc entity.Entity, path *PathfindingComponent) (maps.EdgeRef, bool) {
	planned := &path.planned
	if !planned.held || !planned.found || path.Target == nil {
		return maps.EdgeRef{}, false
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return maps.EdgeRef{}, false
	}

	node, ok := s.Mesh().Locate(physicsComponent.Body.Position)
	if !ok {
		return maps.EdgeRef{}, false
	}

	at := slices.Index(planned.route, node)
	if at < 0 {
		return maps.EdgeRef{}, false
	}

	nodes := s.Base.NavigationGraph.Nodes

	// An npc that has come up to a doorway that is shut stands in its node, and waits there for
	// the air to be right, so the doorway is the one ahead of it still
	if at < len(planned.route) && planned.route[at] < len(nodes) && nodes[planned.route[at]].Door {
		if edge, ok := s.AirLockDoorwayAt(planned.route[at]); ok && !s.DoorHeld(edge) {
			return edge, true
		}
	}

	for _, next := range planned.route[at+1:] {
		if next < len(nodes) && nodes[next].Door {
			return s.AirLockDoorwayAt(next)
		}
	}

	return maps.EdgeRef{}, false
}
