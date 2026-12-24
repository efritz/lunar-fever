package menu

import (
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type PauseMenu struct {
	*window.Context
	transition *view.Transition

	// resume is true from the key that resumes until the update after, which closes the menu. A
	// menu that is closing gives the game beneath the focus at once, and the game would read the
	// same escape and open the pause menu again.
	resume bool
}

// PauseMenu returns the menu shown over a game that is paused. A game paused in a cutscene or
// the tutorial gives skip, which skips it, and the menu offers Skip scene under Resume; one with
// nothing to skip gives nil. Space and escape resume.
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
	if m.resume {
		m.transition.Close()
		return
	}

	if hasFocus && (m.Keyboard.IsKeyNewlyDown(glfw.KeySpace) || m.Keyboard.IsKeyNewlyDown(glfw.KeyEscape)) {
		m.resume = true
	}
}

func (m *PauseMenu) Render(elapsedMs int64) {}

func (m *PauseMenu) IsOverlay() bool {
	return false
}
