package screenshot

import (
	"fmt"
	"sort"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/debug"
	"github.com/efritz/lunar-fever/internal/game/client/gameplay"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
)

// screens are the views that a script can begin at. Every other view is reached from one of
// these by what a player does: escape in a game opens the pause menu, tab held opens the
// objective, and so on.
var screens = map[string]func(ctx *window.Context, screens *menu.Screens, terminal *debug.Terminal) (view.View, *client.GameContext){
	"gameplay": func(ctx *window.Context, screens *menu.Screens, terminal *debug.Terminal) (view.View, *client.GameContext) {
		v := gameplay.New(ctx, screens, terminal)

		// A game that could not be loaded ends the game when it is initialized, and has no context
		if g, ok := v.(*gameplay.Gameplay); ok {
			return v, g.GameContext
		}

		return v, nil
	},

	"main": func(_ *window.Context, screens *menu.Screens, _ *debug.Terminal) (view.View, *client.GameContext) {
		return screens.MainMenu(), nil
	},

	"editor": func(_ *window.Context, screens *menu.Screens, _ *debug.Terminal) (view.View, *client.GameContext) {
		return screens.Editor(), nil
	},
}

// Screens returns the names of the screens a script can begin at.
func Screens() []string {
	names := make([]string, 0, len(screens))
	for name := range screens {
		names = append(names, name)
	}

	sort.Strings(names)
	return names
}

// NewScreen returns the view that a script begins at, and the game in it if it is one. The
// screens it leads to send nothing to the network.
func NewScreen(name string, ctx *window.Context, terminal *debug.Terminal) (view.View, *client.GameContext, error) {
	build, ok := screens[name]
	if !ok {
		return nil, nil, fmt.Errorf("no screen is called %q, and those that are are %s", name, strings.Join(Screens(), " "))
	}

	played := menu.NewScreens(ctx, func(ctx *window.Context, played *menu.Screens) view.View {
		v, _ := screens["gameplay"](ctx, played, terminal)
		return v
	}).Offline()

	v, game := build(ctx, played, terminal)
	return v, game, nil
}
