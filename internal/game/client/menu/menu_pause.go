package menu

import (
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type PauseMenu struct {
	*window.Context
	transition *view.Transition
}

// PauseMenu returns the menu shown over a game that is paused. A game paused in a cutscene gives
// skip, which skips it, and the menu offers Skip scene under Resume; one with no cutscene gives nil.
func (s *Screens) PauseMenu(skip func()) view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, &PauseMenu{Context: s.engineCtx, transition: transition})
		menu.SetTitle("PAUSED", "The base waits for you.")
		menu.AddEntry("Resume", transition.Close)
		if skip != nil {
			menu.AddEntry("Skip scene", func() {
				skip()
				transition.Close()
			})
		}
		menu.AddEntry("Main menu", s.load(s.MainMenu))
		menu.AddEntry("Feedback", func() { s.engineCtx.ViewManager.Add(s.FeedbackMenu()) })
		menu.AddEntry("Controls", func() { s.engineCtx.ViewManager.Add(s.ControlsMenu()) })
		menu.AddChangingEntry(s.playStatsLabel, s.choosePlayStats)
		menu.AddEntry("Exit", s.engineCtx.Quit)

		return menu
	})
}

func (m *PauseMenu) Init() {}

func (m *PauseMenu) Exit() {}

func (m *PauseMenu) Update(elapsedMs int64, hasFocus bool) {
	if hasFocus && m.Keyboard.IsKeyNewlyDown(glfw.KeySpace) {
		m.transition.Close()
	}
}

func (m *PauseMenu) Render(elapsedMs int64) {}

func (m *PauseMenu) IsOverlay() bool {
	return false
}
