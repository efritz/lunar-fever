package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/editor"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type EditorMenu struct {
	*window.Context
	editor     *editor.Editor
	transition *view.Transition
	saveErr    error
}

// EditorMenu returns the menu shown over the given editor.
func (s *Screens) EditorMenu(editor *editor.Editor) view.View {
	return s.transition(func(transition *view.Transition) view.View {
		delegate := &EditorMenu{Context: s.engineCtx, editor: editor, transition: transition}

		menu := NewMenu(s.engineCtx, transition, delegate)
		menu.AddEntry("Save", func() { delegate.saveErr = editor.Save() })
		menu.AddEntry("Cancel", transition.Close)
		menu.AddEntry("Main menu", s.load(s.MainMenu))

		return menu
	})
}

func (m *EditorMenu) Init() {
}

func (m *EditorMenu) Exit() {}

func (m *EditorMenu) Update(elapsedMs int64, hasFocus bool) {
	if m.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		m.transition.Close()
	}
}

func (m *EditorMenu) Render(elapsedMs int64) {
	alpha := m.transition.Alpha()

	m.SpriteBatch.Begin()
	m.SpriteBatch.FillRect(0, 0, constants.DisplayWidth, constants.DisplayHeight, rendering.Color{0, 0, 0, 0.75 * alpha})

	status := "All changes saved"
	if m.saveErr != nil {
		status = "Save failed: " + m.saveErr.Error()
	} else if m.editor.HasUnsavedChanges() {
		status = "Unsaved changes"
	}

	m.SpriteBatch.DrawText(
		m.Font,
		float32(128),
		float32(96),
		status,
		rendering.WithTextScale(0.25),
		rendering.WithTextColor(rendering.Color{1, 1, 1, 0.5 * alpha}),
	)
	m.SpriteBatch.End()
}
