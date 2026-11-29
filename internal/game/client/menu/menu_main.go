package menu

import (
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/updates"
)

// MainMenu returns the menu the game starts in.
func (s *Screens) MainMenu() view.View {
	updater, err := updates.NewUpdater()
	if err != nil {
		panic(err)
	}

	hasUpdate, err := updater.HasUpdate()
	if err != nil {
		panic(err)
	}

	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, nil)
		if hasUpdate {
			menu.AddEntry("Download update", func() {
				if err := updater.Update(); err != nil {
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
