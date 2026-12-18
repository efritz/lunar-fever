package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type ObjectiveMenu struct {
	*window.Context
	transition *view.Transition
	texture    rendering.Texture

	// hosts is asked on every frame for how far the objective of the game beneath the
	// panel has got, which goes on while the panel is up.
	hosts func() world.Hosts

	// patient is asked on every frame for the name of Patient Zero with its title, and false
	// when no body has it.
	patient func() (string, bool)
}

// ObjectiveMenu returns the panel shown over the game for as long as tab is held. It
// shows what the game asks of the player and how far that has got, which it asks of
// hosts on every frame, and names Patient Zero, which it asks of patient.
func (s *Screens) ObjectiveMenu(hosts func() world.Hosts, patient func() (string, bool)) view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return &ObjectiveMenu{Context: s.engineCtx, transition: transition, hosts: hosts, patient: patient}
	})
}

func (m *ObjectiveMenu) Init() {
	m.texture = sprites.Load(m.Atlas).Icons.Objectives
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

	hosts := m.hosts()
	color := rendering.Color{0, 0, 0, m.transition.Alpha()}
	m.drawCentered(constants.DisplayHeight/2-20, "OBJECTIVE", 0.4, color)
	m.drawCentered(constants.DisplayHeight/2+20, world.ObjectiveText, 0.6, color)
	m.drawCentered(constants.DisplayHeight/2+60, hosts.Progress(), 0.4, color)
	if name, ok := m.patient(); ok {
		m.drawCentered(constants.DisplayHeight/2+100, name, 0.4, color)
	}
	m.SpriteBatch.End()
}

// drawCentered draws a line of text with its baseline at y and its middle in the middle of
// the window. It is for between Begin and End.
func (m *ObjectiveMenu) drawCentered(y float32, text string, scale float32, color rendering.Color) {
	x := (constants.DisplayWidth - m.Font.Width(text, scale)) / 2
	m.SpriteBatch.DrawText(m.Font, x, y, text, rendering.WithTextScale(scale), rendering.WithTextColor(color))
}

func (m *ObjectiveMenu) IsOverlay() bool {
	return true
}
