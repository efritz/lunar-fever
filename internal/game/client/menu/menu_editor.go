package menu

import (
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
		menu.SetTitle("TILE EDITOR", "")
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

// Render says under the title whether what is edited is saved.
func (m *EditorMenu) Render(elapsedMs int64) {
	alpha := m.transition.Alpha()

	status, color := "All changes saved", dimTextColor(alpha)
	if m.saveErr != nil {
		status, color = "Save failed: "+m.saveErr.Error(), errorColor(alpha)
	} else if m.editor.HasUnsavedChanges() {
		status, color = "Unsaved changes", noteColor(alpha)
	}

	m.SpriteBatch.Begin()
	m.SpriteBatch.DrawText(
		m.Font,
		menuLeft,
		subtitleBaseline,
		fit(m.Font, status, subtitleScale, 800),
		rendering.WithTextScale(subtitleScale),
		rendering.WithTextColor(color),
	)
	m.SpriteBatch.End()
}
