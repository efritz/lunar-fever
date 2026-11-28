package menu

import (
	"fmt"
	"time"

	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor"
	"github.com/efritz/lunar-fever/internal/gameplay/updates"
)

func NewMainMenu(engineCtx *engine.Context, gameplayFactory func(*engine.Context) view.View) view.View {
	updater, err := updates.NewUpdater()
	if err != nil {
		panic(err)
	}

	menu := NewMenu(engineCtx, nil)
	hasUpdate, err := updater.HasUpdate()
	if err != nil {
		panic(err)
	}
	if hasUpdate {
		menu.AddEntry("Download update", func() {
			if err := updater.Update(); err != nil {
				panic(err)
			}
		})
	}
	menu.AddEntry("Play", func() {
		Load(engineCtx, gameplayFactory(engineCtx), fakeLoader)
	})
	menu.AddEntry("Tile editor", func() {
		menuFactory := func(ed *editor.Editor) view.View {
			return NewEditorMenu(engineCtx, ed, gameplayFactory)
		}

		Load(engineCtx, editor.NewEditor(engineCtx, menuFactory), fakeLoader)
	})
	menu.AddEntry("Exit", engineCtx.Game.Stop)

	return menu
}

// loadMainMenu returns what a menu entry that goes back to the main menu does when chosen.
func loadMainMenu(engineCtx *engine.Context, gameplayFactory func(*engine.Context) view.View) func() {
	return func() {
		mainMenu := view.NewTransitionView(NewMainMenu(engineCtx, gameplayFactory), engineCtx.ViewManager)
		Load(engineCtx, mainMenu, fakeLoader)
	}
}

var fakeLoader = func() {
	total := 5
	interval := time.Second / 4 * 0

	for i := 0; i < total; i++ {
		fmt.Printf("Loading %d of %d...\n", i+1, total)
		time.Sleep(interval)
	}

	fmt.Printf("Done!\n")
}
