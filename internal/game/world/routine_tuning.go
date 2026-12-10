package world

// RoutineTuning is the numbers of how an npc keeps its routine (routine.go).
type RoutineTuning struct {
	// AtStopRadius is how near the middle of its tile a body is to be at a stop, in units. An npc
	// that has stopped walking this near has arrived, and begins to stand its dwell.
	AtStopRadius float32

	// RetryMs is how long an npc that has stopped walking short of its stop waits before it is
	// sent to the stop again, and GiveUpMs how long at a step, without having arrived, it takes
	// before the step is given up and the next is begun.
	RetryMs  int64
	GiveUpMs int64

	// ResumeMs is how long an npc that was sent elsewhere by an order that was not its routine's
	// waits, once it has no target again, before its routine resets and it goes on from the head.
	ResumeMs int64

	// SettleRetries is how many times an npc that has stopped short of its stop is sent to it again
	// before it settles for where it is, which is the most it can do when another body is standing at
	// the stop.
	SettleRetries int64
}

// DefaultRoutineTuning returns the numbers as they were tuned by hand: a stop is a tile and a
// half across, an npc that stopped short tries again after a second, and a step that has taken
// two minutes and has not been reached is given up. An npc that was sent elsewhere goes back to the
// head of its loop three seconds after it has nowhere to go.
func DefaultRoutineTuning() RoutineTuning {
	return RoutineTuning{
		AtStopRadius: 48,
		RetryMs:      1000,
		GiveUpMs:     120_000,
		ResumeMs:     3000,

		SettleRetries: 3,
	}
}
