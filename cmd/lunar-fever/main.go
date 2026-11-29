package main

import (
	"os"

	"github.com/efritz/lunar-fever/assets"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
)

func main() {
	config := engine.Config{
		Window: rendering.Config{
			Title:  constants.WindowTitle,
			Width:  constants.DisplayWidth,
			Height: constants.DisplayHeight,
			Font:   "Roboto-Light",
			Assets: assets.Source{},
		},
		StepMs: constants.StepMs,
	}

	err := engine.Run(config, func(engineCtx *engine.Context) view.View {
		screens := menu.NewScreens(engineCtx, client.NewGameplay)

		// An unattended profiling run has no one to click through the menu
		if os.Getenv("LUNAR_FEVER_START") == "gameplay" {
			return screens.Gameplay()
		}

		return screens.MainMenu()
	})
	if err != nil {
		panic(err)
	}
}
