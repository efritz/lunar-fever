package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/system"

// Clock returns the world's clock: the game milliseconds that the update systems have been told,
// added up, from the start of the world. It is the one time that the systems share, and the only
// one a result may depend on, since the wall clock is not allowed (the simulation_determinism
// linter). It counts less while the game hands the systems less time, as the radial menu does.
func (w *World) Clock() int64 {
	return w.clock
}

// SetClock sets the clock to a time in game milliseconds. It returns false, changing nothing, for
// a time before the start of the world. The debug console calls it, and so can a test or a
// scenario: nothing but a schedule of routines reads the clock, so setting it moves a day or a night
// and nothing else.
func (w *World) SetClock(ms int64) bool {
	if ms < 0 {
		return false
	}

	w.clock = ms

	return true
}

// clockSystem adds the time of each update to the clock. It is the first system to run, so that
// every other system of the update reads the same time.
type clockSystem struct {
	*World
}

func NewClockSystem(ctx *World) system.System {
	return &clockSystem{World: ctx}
}

func (s *clockSystem) Process(elapsedMs int64) {
	s.clock += elapsedMs
}
