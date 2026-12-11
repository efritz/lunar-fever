package render

import (
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

const (
	// worldLabelScale is the size of a name drawn over the world: the thing the player would
	// work at, and what the radial menu is open on and why a choice of it is grey.
	worldLabelScale = float32(0.34)

	// worldLabelAscent and worldLabelDescent are how far above and below its baseline the text of
	// a label reaches at a scale of one, as a share of the size of the font's glyphs (50 pixels):
	// the plate behind it covers them both.
	worldLabelAscent  = float32(38)
	worldLabelDescent = float32(12)

	// worldLabelPadding is how far the plate reaches past the text on every side.
	worldLabelPadding = float32(3)
)

// worldLabelPlate is the color of the plate a label over the world is drawn on. The floor is
// light and busy, and pale text drawn on it alone cannot be read.
var worldLabelPlate = rendering.Color{R: 0.08, G: 0.08, B: 0.1, A: 0.78}

// drawWorldLabel draws text centered on x with its baseline at y, at worldLabelScale, in a color,
// on a dark plate. It is for a name drawn in the world, over the floor and the bodies, between
// Begin and End of a batch that draws in the world.
func drawWorldLabel(sb *rendering.SpriteBatch, font *rendering.Font, x, y float32, text string, color rendering.Color) {
	width := font.Width(text, worldLabelScale)
	top := y - worldLabelAscent*worldLabelScale - worldLabelPadding
	bottom := y + worldLabelDescent*worldLabelScale + worldLabelPadding

	sb.FillRect(x-width/2-worldLabelPadding, top, width+2*worldLabelPadding, bottom-top, worldLabelPlate)
	sb.DrawText(font, x-width/2, y, text, rendering.WithTextScale(worldLabelScale), rendering.WithTextColor(color))
}
