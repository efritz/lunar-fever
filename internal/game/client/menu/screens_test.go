package menu

import (
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fadeMs is longer than a view takes to fade in or out.
const fadeMs = 1000

// stubView is a view that does nothing but count how often it was ended.
type stubView struct {
	exits int

	// newGame says that the last game made was a new game, which plays the scenes of its level.
	newGame bool
}

func (v *stubView) Init()                                 {}
func (v *stubView) Exit()                                 { v.exits++ }
func (v *stubView) Update(elapsedMs int64, hasFocus bool) {}
func (v *stubView) Render(elapsedMs int64)                {}
func (v *stubView) IsOverlay() bool                       { return false }

// testScreens returns the screens of a game whose gameplay view is a stub, and the number
// of games made from them. No window is opened: the view manager is never started, so no
// view loads a texture, and nothing is drawn.
func testScreens() (*Screens, *window.Context, *stubView, *int) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
		ViewManager:  view.NewManager(),
	}

	games := 0
	gameplay := &stubView{}
	screens := NewScreens(engineCtx, func(_ *window.Context, _ *Screens, newGame bool) view.View {
		games++
		gameplay.newGame = newGame
		return gameplay
	})

	// No test reaches the release server: one that sends feedback says where it goes.
	screens.sendFeedback = func(string) error { return nil }

	return screens, engineCtx, gameplay, &games
}

// tapKey presses and releases a key, with an update of every view while it is newly down.
func tapKey(engineCtx *window.Context, key glfw.Key) {
	engineCtx.Keyboard.OnKeyChange(key, glfw.Press)
	engineCtx.Keyboard.Update()
	engineCtx.ViewManager.Update(0)

	engineCtx.Keyboard.OnKeyChange(key, glfw.Release)
	engineCtx.Keyboard.Update()
}

// awaitLoaded waits for the view that Load is building to be shown by itself: the views
// before it and the loading view have faded out.
func awaitLoaded(t *testing.T, engineCtx *window.Context) {
	t.Helper()

	// The views before fade out, which leaves the loading view alone until the build is done.
	engineCtx.ViewManager.Update(fadeMs)
	require.Eventually(t, func() bool {
		engineCtx.ViewManager.Update(0)
		return engineCtx.ViewManager.NumViews() == 2
	}, time.Second, time.Millisecond, "the built view is added on an update of the game")

	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 1, engineCtx.ViewManager.NumViews(), "the loading view fades out and leaves the built one")
}

func TestLoadShowsTheViewOnceItIsBuilt(t *testing.T) {
	_, engineCtx, _, _ := testScreens()
	previous, target := &stubView{}, &stubView{}
	engineCtx.ViewManager.Add(previous)

	release := make(chan struct{})
	Load(engineCtx, func() view.View {
		<-release
		return target
	})
	assert.Equal(t, 1, previous.exits, "the views before are gone as soon as loading begins")

	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews(), "only the loading view is shown while the build runs")

	close(release)
	awaitLoaded(t, engineCtx)
	assert.Zero(t, target.exits)
}

func TestPauseMenuResumes(t *testing.T) {
	screens, engineCtx, gameplay, _ := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)

	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews(), "the menu fades before it leaves")

	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews())
	assert.Zero(t, gameplay.exits, "the game is still there beneath")
}

func TestPauseMenuLeadsToTheMainMenuAndBackToTheGame(t *testing.T) {
	screens, engineCtx, gameplay, games := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 1, *games)
	require.False(t, gameplay.newGame)

	// The second entry of the pause menu is the main menu.
	tapKey(engineCtx, glfw.KeyDown)
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 1, gameplay.exits, "the game ends when the main menu is loaded")

	awaitLoaded(t, engineCtx)

	// The first entry of the main menu starts a game.
	tapKey(engineCtx, glfw.KeyEnter)
	awaitLoaded(t, engineCtx)
	assert.Equal(t, 2, *games, "playing from the main menu starts the game again")
	assert.True(t, gameplay.newGame, "as a new game, which plays the scenes of its level")
}

func TestAnOfflineGameSendsNoFeedback(t *testing.T) {
	sent := false
	screens := &Screens{sendFeedback: func(string) error { sent = true; return nil }}

	assert.Same(t, screens, screens.Offline(), "it is the screens that are offline, and they are returned to be chained")

	err := screens.sendFeedback("something that a script typed and entered")
	assert.ErrorIs(t, err, errOffline)
	assert.False(t, sent, "nothing reached what sends")
}

func TestEndMenuStartsANewGameOrLeadsToTheMainMenu(t *testing.T) {
	screens, engineCtx, _, games := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.EndMenu(world.Lost))
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 1, *games)

	// The first entry is to play again.
	tapKey(engineCtx, glfw.KeyEnter)
	awaitLoaded(t, engineCtx)
	assert.Equal(t, 2, *games, "the game that ended is replaced by a new one")

	engineCtx.ViewManager.Add(screens.EndMenu(world.Won))
	engineCtx.ViewManager.Update(fadeMs)

	// The second is the main menu, whose first entry starts a game.
	tapKey(engineCtx, glfw.KeyDown)
	tapKey(engineCtx, glfw.KeyEnter)
	awaitLoaded(t, engineCtx)
	tapKey(engineCtx, glfw.KeyEnter)
	awaitLoaded(t, engineCtx)
	assert.Equal(t, 3, *games)
}

func TestEndMenuSaysHowTheGameEnded(t *testing.T) {
	assert.NotEqual(t, endTitle(world.Won), endTitle(world.Lost))
	assert.NotEqual(t, endLine(world.Won), endLine(world.Lost))
}
