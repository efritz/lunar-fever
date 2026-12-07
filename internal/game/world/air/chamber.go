package air

import "github.com/efritz/lunar-fever/internal/game/maps/rooms"

// Hold starts bringing a room, the chamber of an air lock, to a pressure over a few seconds
// (Tuning.CycleMs), and has Refill leave it alone from then on, until Release. It returns false
// for the outside.
func (a *Air) Hold(id rooms.ID, target float32) bool {
	if id <= rooms.Outside {
		return false
	}

	state := a.roomState(id)
	state.Held, state.Target = true, min(1, max(0, target))

	return true
}

// Release lets Refill act on a room again. The room keeps the pressure it has.
func (a *Air) Release(id rooms.ID) {
	if id > rooms.Outside {
		a.roomState(id).Held = false
	}
}

// Cycling returns true while a room is being brought to the pressure it was given by Hold, and
// has not come to it.
func (a *Air) Cycling(id rooms.ID) bool {
	state := a.RoomState(id)
	return state.Held && state.Pressure != state.Target
}

// Steady returns true if the pressure of a room can be read: it is not being brought to
// another, and has not changed by more than Tuning.SteadyPerSecond over the last update. The
// outside is always steady.
func (a *Air) Steady(id rooms.ID) bool {
	state := a.RoomState(id)
	return !(state.Held && state.Pressure != state.Target) && state.Drift <= a.tuning.SteadyPerSecond
}

// Cycle brings each room that was given a pressure by Hold a step nearer to it, for an update.
func (a *Air) Cycle(elapsedMs int64) {
	step := float32(elapsedMs) / a.tuning.CycleMs

	for id := 1; id < len(a.roomStates); id++ {
		state := &a.roomStates[id]
		if !state.Held || state.Pressure == state.Target {
			continue
		}

		if state.Pressure < state.Target {
			state.Pressure = min(state.Target, state.Pressure+step)
		} else {
			state.Pressure = max(state.Target, state.Pressure-step)
		}
	}
}

// Track records how much the pressure of each room changed over an update, at the end of it,
// which is what Steady reads.
func (a *Air) Track(elapsedMs int64) {
	if elapsedMs <= 0 {
		return
	}

	seconds := float32(elapsedMs) / 1000
	for id := 1; id < len(a.roomStates); id++ {
		state := &a.roomStates[id]
		state.Drift = abs(state.Pressure-state.last) / seconds
		state.last = state.Pressure
	}
}
