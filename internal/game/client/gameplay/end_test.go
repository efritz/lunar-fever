package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// endedGame is a game over the open room, with a player who is patient zero and one npc,
// that opens menus in a view manager that no window runs.
func endedGame(t *testing.T) (*Gameplay, *window.Context) {
	t.Helper()

	engineCtx := clienttest.EngineContext()
	engineCtx.ViewManager = view.NewManager()
	screens := menu.NewScreens(engineCtx, func(*window.Context, *menu.Screens, bool) view.View { return nil })

	g := newGameplay(engineCtx, screens, openRoomLevel())
	g.updateSystemManager.Init()

	return g, engineCtx
}

func TestInfectingTheLastHostWinsTheGameAndShowsThePanelOnce(t *testing.T) {
	g, engineCtx := endedGame(t)
	g.Update(constants.StepMs, true)
	require.Equal(t, world.Playing, g.ended)
	require.Zero(t, engineCtx.ViewManager.NumViews())

	require.True(t, world.Infect(g.World, g.NpcCollection.Entities()[0]))
	g.Update(constants.StepMs, true)
	assert.Equal(t, world.Won, g.ended)

	engineCtx.ViewManager.Update(0)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews(), "the panel of the end is up")

	g.Update(constants.StepMs, true)
	engineCtx.ViewManager.Update(0)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews(), "and is put up once")
}

func TestTheDeathOfTheLastInfectedBodyLosesTheGame(t *testing.T) {
	g, engineCtx := endedGame(t)

	world.Damage(g.World, g.PlayerCollection.Entities()[0], 1000)
	g.Update(constants.StepMs, true)
	assert.Equal(t, world.Lost, g.ended)

	engineCtx.ViewManager.Update(0)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews())
}
