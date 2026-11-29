package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type ObjectiveMenu struct {
	*window.Context
	transition *view.Transition
	texture    rendering.Texture
}

// ObjectiveMenu returns the panel shown over the game for as long as tab is held.
func (s *Screens) ObjectiveMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return &ObjectiveMenu{Context: s.engineCtx, transition: transition}
	})
}

func (m *ObjectiveMenu) Init() {
	m.texture = m.TextureLoader.Load("base").Region(7*32, 0*32, 32, 32)
}

func (m *ObjectiveMenu) Exit() {}

func (m *ObjectiveMenu) Update(elapsedMs int64, hasFocus bool) {
	if !m.Keyboard.IsKeyDown(glfw.KeyTab) {
		m.transition.Close()
		return
	}
}

func (m *ObjectiveMenu) Render(elapsedMs int64) {
	m.SpriteBatch.Begin()
	m.SpriteBatch.Draw(
		m.texture,                 // texture
		constants.DisplayWidth/4,  // x
		constants.DisplayHeight/4, // y
		constants.DisplayWidth/2,  // w
		constants.DisplayHeight/2, // h
		rendering.WithColor(rendering.Color{1, 1, 1, .75 * m.transition.Alpha()}))
	m.SpriteBatch.End()
}

func (m *ObjectiveMenu) IsOverlay() bool {
	return true
}
