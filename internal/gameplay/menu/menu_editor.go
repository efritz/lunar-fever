package menu

import (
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

	menu.AddEntry("Save", &saveEditorMenuEntry{menu: delegate})
	menu.AddEntry("Cancel", &resumeMenuEntry{beginExiting: v.BeginExiting})
	menu.AddEntry("Main menu", &mainMenuEntry{Context: engineCtx, gameplayFactory: gameplayFactory})

	return v
}

func (m *EditorMenu) Init() {
	m.texture = m.TextureLoader.Load("base").Region(7*32, 1*32, 32, 32)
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
		rendering.DisplayWidth,  // w
		rendering.DisplayHeight, // h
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

type saveEditorMenuEntry struct {
	menu *EditorMenu
}

func (e *saveEditorMenuEntry) OnSelect() {
	e.menu.saveErr = e.menu.editor.Save()
}

type mainMenuEntry struct {
	*engine.Context
	gameplayFactory func(*engine.Context) view.View
}

func (e *mainMenuEntry) OnSelect() {
	mainMenu := view.NewTransitionView(NewMainMenu(e.Context, e.gameplayFactory), e.ViewManager)
	Load(e.Context, mainMenu, fakeLoader)
}
