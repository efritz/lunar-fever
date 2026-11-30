package simulation

// Block says what an npc that did not arrive was stopped by at the end of a run. An
// npc stopped by another stopped npc is traced back to whatever is at the head of the queue.
type Block int

const (
	// BlockNone is an npc that arrived, or was never sent anywhere.
	BlockNone Block = iota

	// BlockMoving is an npc that was not stopped by a body when the run ended. It
	// was still on its way, usually by a detour.
	BlockMoving

	// BlockIdle is an npc stopped by a body that had nowhere to go, or queued
	// behind one that was.
	BlockIdle

	// BlockDeadlock is an npc in, or queued behind, a ring of npcs that have each
	// stopped for the next.
	BlockDeadlock

	// BlockBusy is an npc stopped by, or queued behind, a body that still had
	// somewhere to go and was not itself stopped by a body.
	BlockBusy
)

func (b Block) String() string {
	return [...]string{"none", "moving", "idle", "deadlock", "busy"}[b]
}

// endBlock traces what an actor is stopped by through the actors that are stopped in turn.
// The second value is the number of actors between this one and the head of its queue.
func endBlock(actor *actorState, actors []*actorState) (Block, int) {
	if actor.path == nil || actor.target() == nil {
		return BlockNone, 0
	}
	if actor.path.BlockedMs == 0 {
		return BlockMoving, 0
	}

	first := actor
	seen := map[*actorState]struct{}{actor: {}}
	for depth := 0; ; depth++ {
		var blocker *actorState
		for _, other := range actors {
			if other.entity == actor.path.BlockedBy {
				blocker = other
			}
		}

		switch {
		case blocker == nil:
			return BlockBusy, depth
		case blocker.target() == nil:
			return BlockIdle, depth
		case blocker.path == nil || blocker.path.BlockedMs == 0:
			return BlockBusy, depth
		}

		if blocker == first {
			// The actor is part of the ring, not queued behind it
			return BlockDeadlock, 0
		}
		if _, ok := seen[blocker]; ok {
			return BlockDeadlock, depth + 1
		}
		seen[blocker] = struct{}{}
		actor = blocker
	}
}
