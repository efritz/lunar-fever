package debug

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

// fillBounds fills a rectangle of the world with one color.
func fillBounds(batch *rendering.SpriteBatch, bounds math.Rect, color rendering.Color) {
	batch.FillRect(bounds.Min.X, bounds.Min.Y, bounds.Width(), bounds.Height(), color)
}

const (
	labelScale = float32(0.3)

	// labelHeight is the height of the plate behind a label, and labelPadding how far the
	// plate reaches past each end of the text.
	labelHeight  = float32(16)
	labelPadding = float32(4)

	// labelBaseline is how far below the middle of the plate the baseline of the text lies,
	// which puts digits in the middle of it.
	labelBaseline = float32(4)
)

// labelPlates draws the labels of one frame, each on a plate centered on a point of the
// world. Every plate is drawn before any text, because the batch goes to the graphics card
// whenever the texture changes. The labels are kept between frames so that drawing them
// allocates nothing.
type labelPlates struct {
	labels []labelPlacement
}

// labelPlacement is a label to draw centered on a point of the world.
type labelPlacement struct {
	center math.Vector
	text   string
	width  float32
}

// reset forgets the labels of the frame before.
func (p *labelPlates) reset() {
	p.labels = p.labels[:0]
}

// add draws the plate of a label, whose text is the given width when drawn, and keeps the
// label to be written on it by drawText.
func (p *labelPlates) add(batch *rendering.SpriteBatch, center math.Vector, text string, width float32, plate rendering.Color) {
	plateWidth := width + 2*labelPadding

	batch.FillRect(center.X-plateWidth/2, center.Y-labelHeight/2, plateWidth, labelHeight, plate)
	p.labels = append(p.labels, labelPlacement{center: center, text: text, width: width})
}

// drawText writes every label added since the last reset on its plate.
func (p *labelPlates) drawText(batch *rendering.SpriteBatch, font *rendering.Font) {
	for _, l := range p.labels {
		batch.DrawText(
			font, l.center.X-l.width/2, l.center.Y+labelBaseline, l.text,
			rendering.WithTextScale(labelScale),
			rendering.WithTextColor(rendering.White),
		)
	}
}
