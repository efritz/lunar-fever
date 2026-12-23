package menu

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rowPoint is a point in the row of the entry at the index.
func rowPoint(index int) (x, y float32) {
	return menuLeft + 50, rowTop(index) + entryHeight/2
}

// moveMouse puts the mouse at a point of the window, with an update of the menu.
func moveMouse(menu *Menu, engineCtx *window.Context, x, y float32) {
	engineCtx.Mouse.OnPositionChange(float64(x), float64(y))
	engineCtx.Mouse.Update()
	menu.Update(16, true)
}

// click presses and releases the left button where the mouse is, with an update of the menu
// while it is newly down.
func click(menu *Menu, engineCtx *window.Context) {
	engineCtx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	engineCtx.Mouse.Update()
	menu.Update(16, true)

	engineCtx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)
	engineCtx.Mouse.Update()
}

func TestMouseOverAnEntrySelectsIt(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	x, y := rowPoint(2)
	moveMouse(menu, engineCtx, x, y)
	assert.Equal(t, 2, menu.selected)
	assert.Empty(t, *chosen, "hovering chooses nothing")

	// Enter chooses what the mouse selected.
	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"third"}, *chosen)
}

func TestClickChoosesTheEntryUnderTheMouse(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	x, y := rowPoint(1)
	moveMouse(menu, engineCtx, x, y)
	click(menu, engineCtx)
	assert.Equal(t, []string{"second"}, *chosen)
	assert.Equal(t, 1, menu.selected)

	// A button that is not newly down chooses nothing more.
	menu.Update(16, true)
	engineCtx.Mouse.Update()
	menu.Update(16, true)
	assert.Equal(t, []string{"second"}, *chosen)
}

// A click that arrives with its move, before an update saw the mouse anywhere else.
func TestClickChoosesWithoutAnUpdateOfTheMove(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	x, y := rowPoint(2)
	engineCtx.Mouse.OnPositionChange(float64(x), float64(y))
	click(menu, engineCtx)
	assert.Equal(t, []string{"third"}, *chosen)
}

func TestClickOutsideTheEntriesChoosesNothing(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	for _, point := range [][2]float32{
		{menuLeft + 50, rowTop(0) - 10},              // above the first
		{menuLeft + 50, rowTop(2) + entryHeight + 2}, // below the last
		{menuLeft + entryWidth + 20, rowTop(0) + 10}, // right of the rows
		{4, rowTop(0) + 10},                          // left of the rows
		{menuLeft + 50, rowTop(1) - 2},               // between two rows
	} {
		moveMouse(menu, engineCtx, point[0], point[1])
		click(menu, engineCtx)
	}

	assert.Empty(t, *chosen)
	assert.Equal(t, 0, menu.selected, "a mouse that is over no entry leaves the selection")
}

// A mouse that rests over an entry does not take the selection back from the keys.
func TestMouseAtRestLeavesTheKeysTheSelection(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	x, y := rowPoint(0)
	moveMouse(menu, engineCtx, x, y)

	tap(menu, engineCtx, glfw.KeyDown)
	assert.Equal(t, 1, menu.selected)
	menu.Update(16, true)
	assert.Equal(t, 1, menu.selected, "the mouse has not moved")

	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"second"}, *chosen)

	// Moving it again takes the selection.
	moveMouse(menu, engineCtx, x+1, y)
	assert.Equal(t, 0, menu.selected)
}

func TestMenuWithNoEntriesTakesNoInput(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	menu := NewMenu(engineCtx, nil, nil)

	require.NotPanics(t, func() {
		tap(menu, engineCtx, glfw.KeyEnter)
		tap(menu, engineCtx, glfw.KeyUp)
		x, y := rowPoint(0)
		moveMouse(menu, engineCtx, x, y)
		click(menu, engineCtx)
	})
}

// clickView moves the mouse to a point and clicks, with an update of every view while the
// button is newly down.
func clickView(engineCtx *window.Context, x, y float32) {
	engineCtx.Mouse.OnPositionChange(float64(x), float64(y))
	engineCtx.Mouse.Update()
	engineCtx.ViewManager.Update(0)

	engineCtx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press)
	engineCtx.Mouse.Update()
	engineCtx.ViewManager.Update(0)

	engineCtx.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release)
	engineCtx.Mouse.Update()
}

// The menus of the game are all one Menu, so that each is chosen by the mouse as the others
// are.
func TestPauseMenuIsChosenByTheMouse(t *testing.T) {
	screens, engineCtx, gameplay, games := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 2, engineCtx.ViewManager.NumViews())

	// Main menu is the second entry.
	x, y := rowPoint(1)
	clickView(engineCtx, x, y)
	assert.Equal(t, 1, gameplay.exits, "the game ends when the main menu is loaded")

	awaitLoaded(t, engineCtx)

	// The first entry of the main menu starts a game.
	x, y = rowPoint(0)
	clickView(engineCtx, x, y)
	awaitLoaded(t, engineCtx)
	assert.Equal(t, 2, *games)
}

func TestEndMenuIsChosenByTheMouse(t *testing.T) {
	screens, engineCtx, gameplay, games := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.EndMenu(world.Won))
	engineCtx.ViewManager.Update(fadeMs)

	x, y := rowPoint(0)
	clickView(engineCtx, x, y)
	awaitLoaded(t, engineCtx)
	assert.Equal(t, 2, *games, "play again starts a new game")
	assert.False(t, gameplay.newGame, "which plays no scene")
}

// The click that opens a menu is still being made while it fades in, and is not read.
func TestClickIsNotReadWhileTheMenuFadesIn(t *testing.T) {
	screens, engineCtx, _, games := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.EndMenu(world.Won))

	x, y := rowPoint(0)
	clickView(engineCtx, x, y)
	assert.Equal(t, 1, *games, "the menu is not yet visible")
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews())
}
