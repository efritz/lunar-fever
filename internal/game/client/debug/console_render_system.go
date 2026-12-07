package debug

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// consoleLines is how many lines of the log are in view above the line being typed.
	consoleLines = 14

	consoleTextScale  = float32(0.28)
	consoleLineHeight = float32(18)
	consolePadding    = float32(8)

	// consoleHeight is the height of the console, from the top of the window: the lines of the
	// log, and the bar the line is typed in.
	consoleHeight = (consoleLines+1)*consoleLineHeight + 3*consolePadding
)

// consoleHint is drawn in the bar, so that the way out is always in view.
const consoleHint = "esc closes"

var (
	consoleBacking   = rendering.Color{0, 0, 0, 0.88}
	consoleBar       = rendering.Color{1, 1, 1, 0.12}
	consoleLogColor  = rendering.Color{0.85, 0.85, 0.85, 1}
	consoleEchoColor = rendering.White
	consoleCursor    = rendering.Color{1, 1, 1, 0.8}
)

// consoleRenderSystem draws the console over the top of the window while it is open: the log, as
// much as fits, and under it the line being typed with its cursor. It is part of the
// interface, drawn in the space of the window and after everything else, over the overlay
// that it controls.
type consoleRenderSystem struct {
	*client.GameContext
	console *Console
}

func NewConsoleRenderSystem(ctx *client.GameContext, console *Console) system.System {
	return &consoleRenderSystem{GameContext: ctx, console: console}
}

func (s *consoleRenderSystem) Process(elapsedMs int64) {
	if !s.console.Open() {
		return
	}

	width := float32(constants.DisplayWidth) - 2*consolePadding
	fits := func(text string) bool { return s.Font.Width(text, consoleTextScale) <= width }

	s.SpriteBatch.Begin()
	s.SpriteBatch.FillRect(0, 0, constants.DisplayWidth, consoleHeight, consoleBacking)

	// The log is laid from the bar up, so that a log with fewer lines than fit sits against it.
	lines := s.console.Log(consoleLines)
	for i, line := range lines {
		y := consolePadding + consoleLineHeight*float32(consoleLines-len(lines)+i+1) - 5

		color := consoleLogColor
		if len(line) > 1 && line[:2] == "> " {
			color = consoleEchoColor
		}

		s.SpriteBatch.DrawText(
			s.Font, consolePadding, y, headFitting(line, fits),
			rendering.WithTextScale(consoleTextScale), rendering.WithTextColor(color),
		)
	}

	barY := consolePadding + consoleLineHeight*consoleLines + consolePadding/2
	s.SpriteBatch.FillRect(0, barY, constants.DisplayWidth, consoleLineHeight+consolePadding, consoleBar)

	// The way out is at the right of the bar, where the line does not reach.
	hintWidth := s.Font.Width(consoleHint, consoleTextScale)
	s.SpriteBatch.DrawText(
		s.Font, float32(constants.DisplayWidth)-consolePadding-hintWidth, barY+consoleLineHeight-3, consoleHint,
		rendering.WithTextScale(consoleTextScale), rendering.WithTextColor(consoleLogColor),
	)

	// A line longer than the bar is shown from its end, so that the cursor stays in view.
	fits = func(text string) bool {
		return s.Font.Width(text, consoleTextScale) <= width-hintWidth-consolePadding
	}
	line, cursor := s.console.Line()
	prompt := "> "
	shown := []rune(line)
	start := 0
	for start < cursor && !fits(prompt+string(shown[start:cursor])) {
		start++
	}

	textY := barY + consoleLineHeight - 3
	s.SpriteBatch.DrawText(
		s.Font, consolePadding, textY, prompt+headFitting(string(shown[start:]), func(text string) bool { return fits(prompt + text) }),
		rendering.WithTextScale(consoleTextScale), rendering.WithTextColor(consoleEchoColor),
	)

	cursorX := consolePadding + s.Font.Width(prompt+string(shown[start:cursor]), consoleTextScale)
	s.SpriteBatch.FillRect(cursorX, barY+consolePadding/2, 1.5, consoleLineHeight-consolePadding/2+2, consoleCursor)
	s.SpriteBatch.End()
}

// headFitting returns the longest start of text that fits, as fits says of text.
func headFitting(text string, fits func(text string) bool) string {
	runes := []rune(text)
	for len(runes) > 0 && !fits(string(runes)) {
		runes = runes[:len(runes)-1]
	}

	return string(runes)
}
