package main

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/assets"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/audio"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/debug"
	"github.com/efritz/lunar-fever/internal/game/client/gameplay"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
)

func main() {
	config := window.Config{
		Window: rendering.Config{
			Title:  constants.WindowTitle,
			Width:  constants.DisplayWidth,
			Height: constants.DisplayHeight,
			Font:   "Roboto-Light",
			Assets: assets.Source{},
		},
		Audio: audio.Config{Assets: assets.Source{}},
	}

	// The true rate is read from the terminal, where nothing is drawn in the window for it.
	rates := debug.OpenRatesLine(os.Stdout)
	config.OnRates = func(r window.Rates) {
		rates.Report(r.Updates, r.Frames, r.DrawsPerFrame)
	}

	err := window.Run(config, func(engineCtx *window.Context) view.View {
		screens := menu.NewScreens(engineCtx, func(engineCtx *window.Context, screens *menu.Screens) view.View {
			return gameplay.New(engineCtx, screens)
		})

		// An unattended profiling run has no one to click through the menu
		if os.Getenv("LUNAR_FEVER_START") == "gameplay" {
			return screens.Gameplay()
		}

		// The game is playable without the release server, so the menu is up at once and the
		// check runs beside it: a check that fails is said in the menu, and one that finds an
		// update gives the menu an entry.
		screens.StartUpdateCheck()

		return screens.MainMenu()
	})

	// Before anything is printed and before any exit, so that what is printed does not
	// land after the rate.
	rates.Clear()

	if err != nil {
		fmt.Fprintln(os.Stderr, "lunar-fever:", err)
		os.Exit(1)
	}
}
