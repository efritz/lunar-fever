package simulation

import (
	"github.com/efritz/lunar-fever/internal/game/world"
)

// answerWatch notes the answers of the npcs of a run to the alarms raised in it: when each answerer
// was sent, arrived, and ended its answer, and whether it cleared the alarm.
type answerWatch struct {
	ctx     *world.World
	actors  []*actorState
	records []AnswerRecord

	// open is, for each actor, the place among the records of the answer it is in, or -1.
	open []int
}

func newAnswerWatch(ctx *world.World, actors []*actorState) *answerWatch {
	w := &answerWatch{ctx: ctx, actors: actors, open: make([]int, len(actors))}
	for i := range w.open {
		w.open[i] = -1
	}

	return w
}

// watch notes the answers as of the end of an update at a time, with the answers that the world has
// said ended in it, and returns true if any actor is answering still, so that a run in which one is
// has not ended.
func (w *answerWatch) watch(ended []world.AlarmAnsweredEvent, timeMs int64) bool {
	for _, e := range ended {
		for i, actor := range w.actors {
			if actor.entity == e.By && w.open[i] >= 0 {
				record := &w.records[w.open[i]]
				record.EndedMs, record.Cleared = timeMs, e.Cleared
				w.open[i] = -1
			}
		}
	}

	answering := false
	for i, actor := range w.actors {
		answer, ok := world.Answering(w.ctx, actor.entity)
		if !ok {
			continue
		}

		answering = true
		if w.open[i] < 0 {
			w.open[i] = len(w.records)
			w.records = append(w.records, AnswerRecord{Actor: actor.spec.Name, Tile: answer.Tile, SentMs: timeMs, ArrivedMs: -1, EndedMs: -1})
		}

		if record := &w.records[w.open[i]]; answer.Phase == world.AnswerLooking && record.ArrivedMs < 0 {
			record.ArrivedMs = timeMs
		}
	}

	return answering
}
