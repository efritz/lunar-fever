package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// NpcWaryEvent says that an npc has become wary of the body the player controls: its suspicion
// reached Tuning.Suspicion.WaryAt from a level that had fallen to nothing. Cause is the signal that
// raised it the most in the update that took it there, CauseAlarm for an answerer that was primed to
// its floor (AnswerAt), and CauseNone for a level that spread or the console raised, which the npc saw
// nothing of itself.
type NpcWaryEvent struct {
	Observer entity.Entity
	Subject  entity.Entity
	Cause    Cause
}

// Reaction is what an npc does about having become wary, which the npcs' table of reactions says
// (npc/reaction.go). A wary npc reacts; a watcher acts against the body it watches, which is not a
// reaction.
type Reaction int

const (
	// ReactionAlarm is going to the nearest alarm and raising it.
	ReactionAlarm Reaction = iota
)

// Name returns the words for a reaction that a test, the console, and a message use.
func (r Reaction) Name() string {
	switch r {
	case ReactionAlarm:
		return "sound the alarm"
	default:
		return ""
	}
}

// NpcReactedEvent says that an npc has taken a reaction, and where to, if it is a place: the tile of
// the alarm it goes to.
type NpcReactedEvent struct {
	Npc      entity.Entity
	Reaction Reaction
	Tile     maps.Tile
}
