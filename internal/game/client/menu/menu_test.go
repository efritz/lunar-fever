package menu

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

// testMenu returns a menu with three entries that record being chosen. No window is opened:
// keys are pressed through the keyboard state directly, and the menu is never drawn.
func testMenu() (*Menu, *window.Context, *[]string) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}

	var chosen []string
	menu := NewMenu(engineCtx, nil, nil)
	for _, name := range []string{"first", "second", "third"} {
		name := name
		menu.AddEntry(name, func() { chosen = append(chosen, name) })
	}

	return menu, engineCtx, &chosen
}

// tap presses and releases a key, with an update of the menu while it is newly down.
func tap(menu *Menu, engineCtx *window.Context, key glfw.Key) {
	engineCtx.Keyboard.OnKeyChange(key, glfw.Press)
	engineCtx.Keyboard.Update()
	menu.Update(16, true)

	engineCtx.Keyboard.OnKeyChange(key, glfw.Release)
	engineCtx.Keyboard.Update()
}

func TestMenuChoosesTheSelectedEntry(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"first"}, *chosen, "the first entry is selected to begin with")

	tap(menu, engineCtx, glfw.KeyDown)
	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"first", "second"}, *chosen)
}

func TestMenuSelectionWrapsAround(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	tap(menu, engineCtx, glfw.KeyUp)
	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"third"}, *chosen, "up from the first entry is the last")

	tap(menu, engineCtx, glfw.KeyDown)
	tap(menu, engineCtx, glfw.KeyEnter)
	assert.Equal(t, []string{"third", "first"}, *chosen, "down from the last entry is the first")
}

func TestMenuDoesNothingWithoutAKey(t *testing.T) {
	menu, _, chosen := testMenu()

	menu.Update(16, true)
	assert.Empty(t, *chosen)
}

func TestMenuHoldingEnterChoosesOnce(t *testing.T) {
	menu, engineCtx, chosen := testMenu()

	engineCtx.Keyboard.OnKeyChange(glfw.KeyEnter, glfw.Press)
	engineCtx.Keyboard.Update()
	menu.Update(16, true)
	engineCtx.Keyboard.Update()
	menu.Update(16, true)

	assert.Equal(t, []string{"first"}, *chosen)
}

type recordingDelegate struct{ updates int }

func (d *recordingDelegate) Init()                                 {}
func (d *recordingDelegate) Exit()                                 {}
func (d *recordingDelegate) Update(elapsedMs int64, hasFocus bool) { d.updates++ }
func (d *recordingDelegate) Render(elapsedMs int64)                {}

func TestMenuUpdatesItsDelegate(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}

	delegate := &recordingDelegate{}
	menu := NewMenu(engineCtx, nil, delegate)
	menu.AddEntry("only", func() {})

	menu.Update(16, true)
	menu.Update(16, true)
	assert.Equal(t, 2, delegate.updates)
	assert.False(t, menu.IsOverlay())
}

func TestUpdateLabel(t *testing.T) {
	for _, tc := range []struct {
		name, current, update, expected string
	}{
		{"both versions", "v0.1.1", "v0.1.2", "Download update (v0.1.1 -> v0.1.2)"},
		{"a build that was not released", "dev (73b1239-dirty)", "v0.1.2", "Download update (dev (73b1239-dirty) -> v0.1.2)"},
		{"a release built again", "v0.1.2", "v0.1.2", "Download update (v0.1.2)"},
		{"a manifest without a version", "v0.1.1", "", "Download update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, updateLabel(tc.current, tc.update))
		})
	}
}
