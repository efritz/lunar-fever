package main

import (
	"os"

	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay"
	"github.com/efritz/lunar-fever/internal/gameplay/menu"
)

func main() {
	err := engine.Run(func(engineCtx *engine.Context) view.View {
		// An unattended profiling run has no one to click through the menu
		if os.Getenv("LUNAR_FEVER_START") == "gameplay" {
			return gameplay.NewGameplay(engineCtx)
		}

		return view.NewTransitionView(menu.NewMainMenu(engineCtx, gameplay.NewGameplay), engineCtx.ViewManager)
	})
	if err != nil {
		panic(err)
	}
}
