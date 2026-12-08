package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const (
	// The list of controls is a column at the right of the window, beside the entry that
	// goes back: the keys at controlsKeysX and what each does at controlsDoesX.
	controlsKeysX = 500
	controlsDoesX = 640
	controlsTop   = 96
	controlsStep  = 21
	controlsGap   = 14
	controlsScale = 0.28

	controlsDebugHeading = "DEBUG ONLY (console: on cheats)"
)

// controlsDelegate is what is particular to the Controls panel: the list of the controls
// and escape, which goes back.
type controlsDelegate struct {
	*window.Context
	transition *view.Transition

	// back is set when Back is chosen or escape struck, and the panel closes on the next update.
	back bool
}

// ControlsMenu returns the panel that lists the controls, over the menu that opened it. The
// one entry, Back, and escape both close it.
func (s *Screens) ControlsMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return s.controlsMenu(transition)
	})
}

func (s *Screens) controlsMenu(transition *view.Transition) *Menu {
	delegate := &controlsDelegate{Context: s.engineCtx, transition: transition}

	menu := NewMenu(s.engineCtx, transition, delegate)
	menu.SetTitle("CONTROLS", "Escape goes back.")
	menu.AddEntry("Back", func() { delegate.back = true })

	return menu
}

func (d *controlsDelegate) Init() {}

func (d *controlsDelegate) Exit() {}

// Update closes the panel on the update after it was asked to. A view that is closing gives the
// menu beneath the focus at once, and the click on Back would be read by its entry in the same
// pass, choosing Resume under the player's mouse.
func (d *controlsDelegate) Update(elapsedMs int64, hasFocus bool) {
	if d.back {
		d.transition.Close()
		return
	}

	if hasFocus && d.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		d.back = true
	}
}

func (d *controlsDelegate) Render(elapsedMs int64) {
	alpha := d.transition.Alpha()
	y := float32(controlsTop)
	debug := false

	d.SpriteBatch.Begin()
	for _, control := range controlsTable {
		if control.Debug && !debug {
			debug = true
			y += controlsGap

			d.SpriteBatch.DrawText(d.Font, controlsKeysX, y, controlsDebugHeading,
				rendering.WithTextScale(controlsScale), rendering.WithTextColor(NoteColor(alpha)))
			y += controlsStep
		}

		keys, does := FeverColor(alpha), TextColor(alpha)
		if control.Debug {
			keys, does = NoteColor(alpha), DimTextColor(alpha)
		}

		d.SpriteBatch.DrawText(d.Font, controlsKeysX, y, control.Keys, rendering.WithTextScale(controlsScale), rendering.WithTextColor(keys))
		d.SpriteBatch.DrawText(d.Font, controlsDoesX, y,
			Fit(d.Font, control.Does, controlsScale, constants.DisplayWidth-controlsDoesX-32),
			rendering.WithTextScale(controlsScale), rendering.WithTextColor(does))
		y += controlsStep
	}
	d.SpriteBatch.End()
}
