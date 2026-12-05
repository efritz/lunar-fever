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

	// The terminal the game was started in takes the debug commands, for as long as the
	// program runs: every game is handed the same one.
	terminal := debug.OpenTerminal(os.Stdin, os.Stdout)

	// The true rate is read from the terminal, where nothing is drawn in the window for it.
	rates := debug.OpenRatesLine(os.Stdout)
	config.OnRates = func(r window.Rates) {
		rates.Report(r.Updates, r.Frames, r.DrawsPerFrame)
	}

	err := window.Run(config, func(engineCtx *window.Context) view.View {
		screens := menu.NewScreens(engineCtx, func(engineCtx *window.Context, screens *menu.Screens) view.View {
			return gameplay.New(engineCtx, screens, terminal)
		})

		// An unattended profiling run has no one to click through the menu
		if os.Getenv("LUNAR_FEVER_START") == "gameplay" {
			return screens.Gameplay()
		}

		// The game is playable without the release server, so a check that fails only costs
		// the menu its update entry.
		if err := screens.CheckForUpdate(); err != nil {
			fmt.Fprintln(os.Stderr, "update check:", err)
		}

		return screens.MainMenu()
	})

	// Before anything is printed and before any exit, so that neither meets a raw terminal.
	terminal.Close()
	rates.Clear()

	if err != nil {
		fmt.Fprintln(os.Stderr, "lunar-fever:", err)
		os.Exit(1)
	}
}
