package rendering

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheWidthOfTextIsTheAdvanceOfEachOfItsCharacters(t *testing.T) {
	font := newTestFont(t)
	a, _ := font.atlas.glyph('a')
	b, _ := font.atlas.glyph('b')

	assert.Zero(t, font.Width("", 1))
	assert.InDelta(t, a.advance, font.Width("a", 1), 1e-4)
	assert.InDelta(t, a.advance+b.advance, font.Width("ab", 1), 1e-4)
	assert.InDelta(t, a.advance+b.advance, font.Width("ba", 1), 1e-4, "in either order")
}

func TestTheWidthOfTextGrowsWithItsScale(t *testing.T) {
	font := newTestFont(t)

	assert.InDelta(t, 0.4*font.Width("Hello there", 1), font.Width("Hello there", 0.4), 1e-3)
	assert.InDelta(t, 2*font.Width("Hello there", 1), font.Width("Hello there", 2), 1e-3)
}

func TestTheWidthOfTextLeavesOutWhatTheAtlasDoesNotHold(t *testing.T) {
	font := newTestFont(t)

	// Printable ASCII is held, and nothing else is: such characters are left out when text is
	// drawn, and so they have no width
	assert.InDelta(t, font.Width("ab", 1), font.Width("aéb\n\t", 1), 1e-4)
	assert.Positive(t, font.Width(" ", 1), "a space moves the pen though there is nothing to draw")
}

func TestTheWidthOfTextIsHowFarDrawingItMovesThePen(t *testing.T) {
	font := newTestFont(t)

	const x, scale = float32(10), float32(0.4)
	sb := newDrawingBatch()
	sb.DrawText(font, x, 100, "ab", WithTextScale(scale))

	// Two quads, a glyph each. The second is where the pen is after the first, and the glyph's
	// own offset from it.
	vertices := batchVertices(t, sb)
	require.Len(t, vertices, 12)

	b, _ := font.atlas.glyph('b')
	expected := x + font.Width("a", scale) + b.offsetX*scale
	assert.InDelta(t, expected, vertices[6].x, 1e-3)
}
