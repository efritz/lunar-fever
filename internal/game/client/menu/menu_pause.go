package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type PauseMenu struct {
	*window.Context
	transition *view.Transition
	texture    rendering.Texture
}

// PauseMenu returns the menu shown over a game that is paused.
func (s *Screens) PauseMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, &PauseMenu{Context: s.engineCtx, transition: transition})
		menu.AddEntry("Resume", transition.Close)
		menu.AddEntry("Main menu", s.load(s.MainMenu))
		menu.AddEntry("Feedback", func() { s.engineCtx.ViewManager.Add(s.FeedbackMenu()) })
		menu.AddEntry("Exit", s.engineCtx.Quit)

		return menu
	})
}

func (m *PauseMenu) Init() {
	m.texture = sprites.Load(m.Atlas).Icons.Pause
}

func (m *PauseMenu) Exit() {}

func (m *PauseMenu) Update(elapsedMs int64, hasFocus bool) {
	if m.Keyboard.IsKeyNewlyDown(glfw.KeySpace) {
		m.transition.Close()
	}
}

func (m *PauseMenu) Render(elapsedMs int64) {
	m.SpriteBatch.Begin()
	m.SpriteBatch.Draw(
		m.texture,               // texture
		0,                       // x
		0,                       // y
		constants.DisplayWidth,  // w
		constants.DisplayHeight, // h
		rendering.WithColor(rendering.Color{1, 1, 1, m.transition.Alpha()}),
	)
	m.SpriteBatch.End()

	// font.Printf(
	// 	float32(128),
	// 	float32(128),
	// 	strings.ToUpper("PAUSED"),
	// 	rendering.WithTextScale(0.4),
	// 	rendering.WithTextColor(rendering.Color{1, 1, 1, 1}),
	// )
}

func (m *PauseMenu) IsOverlay() bool {
	return false
}
