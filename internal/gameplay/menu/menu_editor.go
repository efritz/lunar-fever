package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor"
	"github.com/go-gl/glfw/v3.2/glfw"
)

type EditorMenu struct {
	*engine.Context
	editor       *editor.Editor
	beginExiting func()
	texture      rendering.Texture
	saveErr      error
}

func NewEditorMenu(engineCtx *engine.Context, editor *editor.Editor, gameplayFactory func(*engine.Context) view.View) view.View {
	delegate := &EditorMenu{Context: engineCtx, editor: editor}
	menu := NewMenu(engineCtx, delegate)
	v := view.NewTransitionView(menu, engineCtx.ViewManager)
	delegate.beginExiting = v.BeginExiting

	menu.AddEntry("Save", func() { delegate.saveErr = editor.Save() })
	menu.AddEntry("Cancel", v.BeginExiting)
	menu.AddEntry("Main menu", loadMainMenu(engineCtx, gameplayFactory))

	return v
}

func (m *EditorMenu) Init() {
	m.texture = m.TextureLoader.White()
}

func (m *EditorMenu) Exit() {}

func (m *EditorMenu) Update(elapsedMs int64, hasFocus bool) {
	if m.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		m.beginExiting()
	}
}

func (m *EditorMenu) Render(elapsedMs int64) {
	m.SpriteBatch.Begin()
	m.SpriteBatch.Draw(
		m.texture,               // texture
		0,                       // x
		0,                       // y
		constants.DisplayWidth,  // w
		constants.DisplayHeight, // h
		rendering.WithColor(rendering.Color{0, 0, 0, 0.75}),
	)
	m.SpriteBatch.End()

	status := "All changes saved"
	if m.saveErr != nil {
		status = "Save failed: " + m.saveErr.Error()
	} else if m.editor.HasUnsavedChanges() {
		status = "Unsaved changes"
	}

	m.Font.Printf(
		float32(128),
		float32(96),
		status,
		rendering.WithTextScale(0.25),
		rendering.WithTextColor(rendering.Color{1, 1, 1, 0.5}),
	)
}
