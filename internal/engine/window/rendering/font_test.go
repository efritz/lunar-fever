package rendering

import (
	"strings"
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
	require.Len(t, vertices, 8)

	b, _ := font.atlas.glyph('b')
	expected := x + font.Width("a", scale) + b.offsetX*scale
	assert.InDelta(t, expected, vertices[4].x, 1e-3)
}

// Text that is laid out ahead is the vertices that drawing it would have written, in the
// color and at the scale it was asked for, and it is drawn as the same texture.
func TestPreparedTextIsWhatDrawTextWouldDraw(t *testing.T) {
	font := newTestFont(t)

	options := []TextOptionFunc{WithTextScale(0.3), WithTextColor(Color{R: 1, G: 0.5, B: 0, A: 0.8})}
	const text = "Walk, or drive the rover é"

	drawn := newDrawingBatch()
	drawn.DrawText(font, 16, 40, text, options...)

	prepared := font.Prepare(16, 40, text, options...)
	replayed := newDrawingBatch()
	replayed.DrawPrepared(prepared)

	assert.Equal(t, drawn.vertices, replayed.vertices)
	assert.Equal(t, drawn.textureID, replayed.textureID)
	assert.Equal(t, drawn.stats.Sprites, replayed.stats.Sprites)
	assert.Equal(t, 20, replayed.stats.Sprites, "a rectangle for each character that has something to draw")
}

func TestPreparedTextOfNothingDrawsNothing(t *testing.T) {
	font := newTestFont(t)
	sb := newDrawingBatch()

	sb.DrawPrepared(font.Prepare(0, 0, "   é"))

	assert.Empty(t, sb.vertices)
	assert.Zero(t, sb.stats.Sprites)
	assert.Zero(t, sb.textureID, "and does not change what the batch is drawing from")
}

// Prepared text that does not fit what is left of the buffer is sent in pieces, whole
// rectangles each, and all of it is drawn.
func TestPreparedTextLongerThanTheBufferIsSentInPieces(t *testing.T) {
	withGL(t, func(scene *glScene) {
		font := newTestFont(t)
		texture := uploadTexture(font.atlas.image) // a texture that GL knows
		font.atlas.uploaded, font.atlas.baked = &texture, false

		long := font.Prepare(0, 0, strings.Repeat("a", SpriteBatchSize+300))

		scene.batch.TakeStats()
		scene.batch.Begin()
		scene.batch.DrawPrepared(long)
		scene.batch.End()

		stats := scene.batch.TakeStats()
		assert.Equal(t, SpriteBatchSize+300, stats.Sprites)
		assert.Equal(t, 2, stats.Flushes, "a full buffer, and what was left of it")
	})
}

func BenchmarkLayingOutTextEveryFrame(b *testing.B) {
	font := newTestFont(&testing.T{})
	sb := newDrawingBatch()

	b.ReportAllocs()
	for b.Loop() {
		sb.vertices = sb.vertices[:0]
		sb.DrawText(font, 16, 40, "Camera to the player", WithTextScale(0.25), WithTextColor(White))
	}
}

func BenchmarkReplayingPreparedText(b *testing.B) {
	font := newTestFont(&testing.T{})
	sb := newDrawingBatch()
	prepared := font.Prepare(16, 40, "Camera to the player", WithTextScale(0.25), WithTextColor(White))

	b.ReportAllocs()
	for b.Loop() {
		sb.vertices = sb.vertices[:0]
		sb.DrawPrepared(prepared)
	}
}
