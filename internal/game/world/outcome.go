package world

// Outcome is whether the game is still being played, and if not, how it ended.
type Outcome int

const (
	// Playing is a game that has neither been won nor lost.
	Playing Outcome = iota

	// Won is a game with no host left to infect, and a living infected body that the
	// player controls.
	Won

	// Lost is a game with no living infected body: nothing the fever has is left to be.
	Lost
)

func (o Outcome) String() string {
	switch o {
	case Won:
		return "Won"
	case Lost:
		return "Lost"
	default:
		return "Playing"
	}
}

// Outcome returns how the game stands, from the hosts as they are when it is asked. It is
// kept nowhere, as Hosts is not.
//
//   - A world with no scientist at all is won: there is no host to infect. Nobody is in the
//     world of a test or a map that places none, and the game asks for a player.
//   - A world with no living infected scientist is lost. The player cannot be switched to a
//     body that is not infected, so nothing is left of theirs. Poison or spores still in the
//     air are not counted.
//   - A world with no living scientist that is not infected, and with a living infected body
//     that is the player's, is won. If the player's body has fallen but another infected
//     scientist is up, the game goes on: the player can move into it (Possess).
//   - Anything else is being played.
func (w *World) Outcome() Outcome {
	hosts := w.Hosts()
	if hosts.Total() == 0 {
		return Won
	}

	if hosts.Infected == 0 {
		return Lost
	}

	if hosts.Uninfected == 0 && w.controlsInfected() {
		return Won
	}

	return Playing
}

// controlsInfected returns true if the player is a body that is infected and has not fallen.
func (w *World) controlsInfected() bool {
	controlled, ok := w.Controlled()
	return ok && !w.Fallen(controlled) && w.Infected(controlled)
}
