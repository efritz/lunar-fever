package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// endTitle and endLine are what the panel of an ended game says of how it ended.
func endTitle(outcome world.Outcome) string {
	if outcome == world.Won {
		return "THE FEVER HAS SPREAD"
	}

	return "THE FEVER IS GONE"
}

func endLine(outcome world.Outcome) string {
	if outcome == world.Won {
		return "No host is left that is not yours."
	}

	return "You have no host of your own."
}

// EndMenu is the panel of a game that has been won or lost. It stands over the game, which
// is not updated beneath it, and leads to a new game or to the main menu.
type EndMenu struct {
	*window.Context
	transition *view.Transition
	texture    rendering.Texture
	outcome    world.Outcome
}

// EndMenu returns the panel shown when the game ended as the outcome says, which is Won or
// Lost.
func (s *Screens) EndMenu(outcome world.Outcome) view.View {
	return s.transition(func(transition *view.Transition) view.View {
		menu := NewMenu(s.engineCtx, transition, &EndMenu{
			Context:    s.engineCtx,
			transition: transition,
			outcome:    outcome,
		})
		menu.AddEntry("Play again", s.load(s.Gameplay))
		menu.AddEntry("Main menu", s.load(s.MainMenu))
		menu.AddEntry("Exit", s.engineCtx.Quit)

		return menu
	})
}

func (m *EndMenu) Init() {
	m.texture = sprites.Load(m.Atlas).Icons.Pause
}

func (m *EndMenu) Exit() {}

func (m *EndMenu) Update(elapsedMs int64, hasFocus bool) {}

func (m *EndMenu) Render(elapsedMs int64) {
	alpha := m.transition.Alpha()

	m.SpriteBatch.Begin()
	m.SpriteBatch.Draw(
		m.texture,               // texture
		0,                       // x
		0,                       // y
		constants.DisplayWidth,  // w
		constants.DisplayHeight, // h
		rendering.WithColor(rendering.Color{1, 1, 1, alpha}),
	)
	m.SpriteBatch.DrawText(m.Font, 128, 64, endTitle(m.outcome),
		rendering.WithTextScale(0.6), rendering.WithTextColor(rendering.Color{1, 1, 1, alpha}))
	m.SpriteBatch.DrawText(m.Font, 128, 96, endLine(m.outcome),
		rendering.WithTextScale(0.3), rendering.WithTextColor(rendering.Color{1, 1, 1, alpha * 0.8}))
	m.SpriteBatch.End()
}

func (m *EndMenu) IsOverlay() bool {
	return false
}
