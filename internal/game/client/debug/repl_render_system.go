package debug

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// replLines is how many lines of the log are in view above the line being typed.
	replLines = 14

	replTextScale  = float32(0.28)
	replLineHeight = float32(18)
	replPadding    = float32(8)

	// replHeight is the height of the console, from the top of the window: the lines of the
	// log, and the bar the line is typed in.
	replHeight = (replLines+1)*replLineHeight + 3*replPadding
)

var (
	replBacking   = rendering.Color{0, 0, 0, 0.88}
	replBar       = rendering.Color{1, 1, 1, 0.12}
	replLogColor  = rendering.Color{0.85, 0.85, 0.85, 1}
	replEchoColor = rendering.White
	replCursor    = rendering.Color{1, 1, 1, 0.8}
)

// replRenderSystem draws the console over the top of the window while it is open: the log, as
// much as fits, and under it the line being typed with its cursor. It is part of the
// interface, drawn in the space of the window and after everything else, over the overlay
// that it controls.
type replRenderSystem struct {
	*client.GameContext
	console *Console
}

func NewReplRenderSystem(ctx *client.GameContext, console *Console) system.System {
	return &replRenderSystem{GameContext: ctx, console: console}
}

func (s *replRenderSystem) Process(elapsedMs int64) {
	if !s.console.Open() {
		return
	}

	width := float32(constants.DisplayWidth) - 2*replPadding
	fits := func(text string) bool { return s.Font.Width(text, replTextScale) <= width }

	s.SpriteBatch.Begin()
	s.SpriteBatch.FillRect(0, 0, constants.DisplayWidth, replHeight, replBacking)

	// The log is laid from the bar up, so that a log with fewer lines than fit sits against it.
	lines := s.console.Log(replLines)
	for i, line := range lines {
		y := replPadding + replLineHeight*float32(replLines-len(lines)+i+1) - 5

		color := replLogColor
		if len(line) > 1 && line[:2] == "> " {
			color = replEchoColor
		}

		s.SpriteBatch.DrawText(
			s.Font, replPadding, y, headFitting(line, fits),
			rendering.WithTextScale(replTextScale), rendering.WithTextColor(color),
		)
	}

	barY := replPadding + replLineHeight*replLines + replPadding/2
	s.SpriteBatch.FillRect(0, barY, constants.DisplayWidth, replLineHeight+replPadding, replBar)

	// A line longer than the bar is shown from its end, so that the cursor stays in view.
	line, cursor := s.console.Line()
	prompt := "> "
	shown := []rune(line)
	start := 0
	for start < cursor && !fits(prompt+string(shown[start:cursor])) {
		start++
	}

	textY := barY + replLineHeight - 3
	s.SpriteBatch.DrawText(
		s.Font, replPadding, textY, prompt+headFitting(string(shown[start:]), func(text string) bool { return fits(prompt + text) }),
		rendering.WithTextScale(replTextScale), rendering.WithTextColor(replEchoColor),
	)

	cursorX := replPadding + s.Font.Width(prompt+string(shown[start:cursor]), replTextScale)
	s.SpriteBatch.FillRect(cursorX, barY+replPadding/2, 1.5, replLineHeight-replPadding/2+2, replCursor)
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
