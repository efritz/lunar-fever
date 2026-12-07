package menu

import (
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// endTitle and endLine are what the panel of an ended game says of how it ended.
func endTitle(outcome world.Outcome) string {
	if outcome == world.Won {
		return "THE FEVER HAS SPREAD"
	}

	return "THE FEVER IS GONE"
}

func endLine(outcome world.Outcome) string {
	if outcome == world.Won {
		return "No host is left that is not yours."
	}

	return "You have no host of your own."
}

// EndMenu returns the panel shown when the game ended as the outcome says, which is Won or
// Lost. It stands over the game, which is not updated beneath it, and leads to a new game or
// to the main menu.
func (s *Screens) EndMenu(outcome world.Outcome) view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, nil)
		menu.SetTitle(endTitle(outcome), endLine(outcome))
		menu.AddEntry("Play again", s.load(s.Gameplay))
		menu.AddEntry("Main menu", s.load(s.MainMenu))
		menu.AddEntry("Exit", s.engineCtx.Quit)

		return menu
	})
}
