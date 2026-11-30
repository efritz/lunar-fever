package menu

import (
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/updates"
)

// CheckForUpdate asks the release server whether there is a binary newer than the one
// running, and has the main menu offer it when there is. It is asked once, where the program
// starts, and not each time the main menu is made: it waits on the network.
func (s *Screens) CheckForUpdate() error {
	updater, err := updates.NewUpdater()
	if err != nil {
		return err
	}

	hasUpdate, err := updater.HasUpdate()
	if err != nil {
		return err
	}

	if hasUpdate {
		s.update = updater
	}

	return nil
}

// MainMenu returns the menu the game starts in.
func (s *Screens) MainMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, nil)
		if s.update != nil {
			menu.AddEntry("Download update", func() {
				if err := s.update.Update(); err != nil {
					panic(err)
				}
			})
		}
		menu.AddEntry("Play", s.load(s.Gameplay))
		menu.AddEntry("Tile editor", s.load(s.Editor))
		menu.AddEntry("Exit", s.engineCtx.Quit)

		return menu
	})
}
