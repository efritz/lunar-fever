package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// AnswerPhase is how far an npc has got with answering an alarm.
type AnswerPhase int

const (
	// AnswerWalking is an answerer on its way to the alarm.
	AnswerWalking AnswerPhase = iota

	// AnswerLooking is an answerer that has arrived, and stands at the alarm looking.
	AnswerLooking
)

// Name returns the words for a phase that a test and the console use.
func (p AnswerPhase) Name() string {
	switch p {
	case AnswerWalking:
		return "walking"
	case AnswerLooking:
		return "looking"
	default:
		return ""
	}
}

// AlarmAnsweredEvent says that the answer of an npc to the alarm on a tile has ended. Cleared is true
// for one that looked, saw nothing, and reset the alarm, and false for one that ended any other way
// (it began to watch, fell, was sent elsewhere, or the alarm was reset), which leaves the alarm as it
// is.
type AlarmAnsweredEvent struct {
	By      entity.Entity
	Tile    maps.Tile
	Cleared bool
}

// AnswerComponent is held by an npc that answers a raised alarm: the one scientist the movement
// system sent to it when it was raised (npc/answer.go). It is added when the npc is sent and taken
// when its answer ends.
type AnswerComponent struct {
	// Tile is the tile of the alarm it answers.
	Tile maps.Tile

	// Phase is whether it is walking there or looking, and RemainingMs what is left of the phase:
	// of Tuning.Answer.GiveUpMs while it walks, and of LookMs while it looks.
	Phase       AnswerPhase
	RemainingMs int64

	// Target is the middle of the alarm's tile, which the answerer's pathfinding target points to
	// while it walks, so that another order given to it is told from this one.
	Target math.Vector
}

type AnswerComponentType struct{}

var answerComponentType = AnswerComponentType{}

func (c *AnswerComponent) ComponentType() AnswerComponentType {
	return answerComponentType
}

// Answering returns what an npc's answer is, and false if it answers no alarm.
func Answering(ctx *World, e entity.Entity) (AnswerComponent, bool) {
	component, ok := ctx.AnswerComponentManager.GetComponent(e)
	if !ok {
		return AnswerComponent{}, false
	}

	return *component, true
}
