package world

import stdmath "math"

// AnswerTuning is the numbers of how an npc answers a raised alarm, as a group of the world's Tuning
// (answer.go). The numbers are chosen, not tuned.
type AnswerTuning struct {
	// Reach is the longest walk to an alarm, in units, of an npc that answers it, which is also how
	// far off in a straight line one is asked for its walk at all.
	Reach float32

	// ArriveReach is how near the middle of the alarm's tile, in units, an answerer begins to look
	// once it is standing.
	ArriveReach float32

	// GiveUpMs is how long an answerer walks before it begins to look wherever it is.
	GiveUpMs int64

	// LookMs is how long an answerer stands looking all round once it has arrived, and
	// LookTurnPerSecond how fast it turns in place while it does, in radians a second, which is for
	// show: it sees all round whichever way it faces.
	LookMs            int64
	LookTurnPerSecond float32
}

// DefaultAnswerTuning returns the numbers as they were chosen: an alarm is answered from about half
// the thirty tiles its siren is heard over, which is the nearest two or three rooms.
func DefaultAnswerTuning() AnswerTuning {
	return AnswerTuning{
		Reach:       16 * 64,
		ArriveReach: 2 * 64,
		GiveUpMs:    30000,

		LookMs:            8000,
		LookTurnPerSecond: stdmath.Pi / 2,
	}
}
