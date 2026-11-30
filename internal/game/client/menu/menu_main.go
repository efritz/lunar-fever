package menu

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/updates"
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

// updateLabel returns the text of the entry that offers an update from the current version
// to the update's. Without the update's there is no difference to show, and the current one
// is left out when it names the update as well: a release that was built again differs
// without a new name.
// The arrow is spelled in ASCII, which is all the font's atlas holds.
func updateLabel(current, update string) string {
	switch {
	case update == "":
		return "Download update"
	case current == update:
		return fmt.Sprintf("Download update (%s)", update)
	default:
		return fmt.Sprintf("Download update (%s -> %s)", current, update)
	}
}

// MainMenu returns the menu the game starts in.
func (s *Screens) MainMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, nil)
		if s.update != nil {
			menu.AddEntry(updateLabel(s.update.Versions()), func() {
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
