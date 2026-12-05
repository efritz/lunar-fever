package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/system"

// GameWonEvent says that the game has been won (Won). It is announced once.
type GameWonEvent struct{}

// GameLostEvent says that the game has been lost (Lost). It is announced once.
type GameLostEvent struct{}

// outcomeSystem announces how the game ended, in the update it ended in, so that whatever
// hears of it (the client, the simulator) does not have to ask every frame. It runs after
// every system that infects or hurts a scientist. The first outcome that is not Playing is
// the end: it is announced and nothing is announced after it, whatever the world does
// next.
type outcomeSystem struct {
	*World

	ended bool
}

func NewOutcomeSystem(ctx *World) system.System {
	return &outcomeSystem{World: ctx}
}

func (s *outcomeSystem) Process(elapsedMs int64) {
	if s.ended {
		return
	}

	switch s.Outcome() {
	case Won:
		s.ended = true
		s.GameWon.Publish(GameWonEvent{})
	case Lost:
		s.ended = true
		s.GameLost.Publish(GameLostEvent{})
	}
}
