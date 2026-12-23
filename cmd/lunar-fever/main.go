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
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"github.com/efritz/lunar-fever/internal/game/client/settings"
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

	// The play stats of this run, which the screens are given when the window is up, and
	// which are told the rates too.
	var stats *playstats.Session

	// The true rate is read from the terminal, where nothing is drawn in the window for it.
	rates := debug.OpenRatesLine(os.Stdout)
	config.OnRates = func(r window.Rates) {
		rates.Report(r)
		if stats != nil {
			stats.AddRates(r)
		}
	}

	err := window.Run(config, func(engineCtx *window.Context) view.View {
		screens := menu.NewScreens(engineCtx, func(engineCtx *window.Context, screens *menu.Screens, newGame bool) view.View {
			return gameplay.New(engineCtx, screens, newGame)
		})

		// Play stats are on if the player chose them in the menus, or the environment says
		stats = screens.PlayStats()
		screens.StartPlayStats(settings.Default(), os.Getenv(playstats.EnvVar))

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

	// What play stats hold is given a second to be sent, and then dropped. The game left
	// (gameplay's Exit) handed it its last batch.
	if stats != nil {
		stats.Close()
	}

	// Before anything is printed and before any exit, so that what is printed does not
	// land after the rate.
	rates.Clear()

	if err != nil {
		fmt.Fprintln(os.Stderr, "lunar-fever:", err)
		os.Exit(1)
	}
}
