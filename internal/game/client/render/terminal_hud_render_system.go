package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// terminalHudWidth is the width of the plate, and terminalHudLineHeight the height of a line
	// of it. It stands healthHudMargin from the top and right of the window.
	terminalHudWidth      = float32(330)
	terminalHudLineHeight = float32(16)

	terminalHudTextScale = float32(0.3)
)

// terminalHudRenderSystem draws what a terminal is showing the player, the roles of the base
// and where each goes, in the top right corner of the window, for as long as the player is
// within reach of the terminal they looked at. It is part of the interface, so it is drawn in
// the space of the window.
type terminalHudRenderSystem struct {
	*client.GameContext
}

func NewTerminalHudRenderSystem(ctx *client.GameContext) system.System {
	return &terminalHudRenderSystem{GameContext: ctx}
}

func (s *terminalHudRenderSystem) Process(elapsedMs int64) {
	lines, ok := s.TerminalReading()
	if !ok {
		return
	}

	plate := terminalHud(len(lines) + 1)

	s.SpriteBatch.Begin()
	fillRect(s.SpriteBatch, plate, healthBarBacking)

	x, y := plate.Min.X+2*healthHudPadding, plate.Min.Y+terminalHudLineHeight
	s.SpriteBatch.DrawText(s.Font, x, y, "Roles of the base", rendering.WithTextScale(terminalHudTextScale), rendering.WithTextColor(rendering.White))
	for i, line := range lines {
		s.SpriteBatch.DrawText(
			s.Font, x, y+float32(i+1)*terminalHudLineHeight, line,
			rendering.WithTextScale(terminalHudTextScale), rendering.WithTextColor(rendering.White),
		)
	}

	s.SpriteBatch.End()
}

// terminalHud returns the plate behind a terminal's lines, given how many there are including
// its title.
func terminalHud(lines int) math.Rect {
	height := float32(lines)*terminalHudLineHeight + 2*healthHudPadding

	return math.Rect{
		Min: math.Vector{X: constants.DisplayWidth - healthHudMargin - terminalHudWidth, Y: healthHudMargin},
		Max: math.Vector{X: constants.DisplayWidth - healthHudMargin, Y: healthHudMargin + height},
	}
}
