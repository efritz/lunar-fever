package rendering

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

// newTestFont returns a font that draws from an atlas only, whose texture is taken as
// already handed to the graphics card: making one needs GL.
func newTestFont(t *testing.T) *Font {
	t.Helper()

	atlas, err := newGlyphAtlas(goregular.TTF)
	require.NoError(t, err)

	texture := NewTexture(7, float32(atlas.image.Bounds().Dx()), float32(atlas.image.Bounds().Dy()))
	atlas.uploaded = &texture

	return &Font{atlas: atlas}
}

// alphaIn returns the largest alpha in the given rectangle of the atlas image.
func alphaIn(atlas *glyphAtlas, x, y, w, h float32) uint8 {
	var largest uint8
	for py := int(y); py < int(y+h); py++ {
		for px := int(x); px < int(x+w); px++ {
			largest = max(largest, atlas.image.Pix[atlas.image.PixOffset(px, py)+3])
		}
	}

	return largest
}

func TestNewGlyphAtlas(t *testing.T) {
	atlas := newTestFont(t).atlas

	e, ok := atlas.glyph('e')
	require.True(t, ok)
	assert.Positive(t, e.w)
	assert.Positive(t, e.h)
	assert.Positive(t, e.advance)
	assert.Negative(t, e.offsetY, "a letter rises above the baseline")
	assert.Equal(t, uint8(0xff), alphaIn(atlas, e.x, e.y, e.w, e.h), "the glyph is drawn in its rectangle")

	// Nothing of a glyph is in the padding around it
	assert.Zero(t, alphaIn(atlas, e.x-glyphAtlasPadding, e.y-glyphAtlasPadding, e.w+2*glyphAtlasPadding, glyphAtlasPadding))
	assert.Zero(t, alphaIn(atlas, e.x-glyphAtlasPadding, e.y, glyphAtlasPadding, e.h))

	space, ok := atlas.glyph(' ')
	require.True(t, ok)
	assert.Zero(t, space.w, "a space has nothing to draw")
	assert.Positive(t, space.advance)

	g, _ := atlas.glyph('g')
	assert.Greater(t, g.offsetY+g.h, float32(0), "a g descends below the baseline")

	_, ok = atlas.glyph('é')
	assert.False(t, ok, "the atlas holds printable ASCII only")
}

func TestGlyphAtlasGlyphsDoNotOverlap(t *testing.T) {
	atlas := newTestFont(t).atlas
	bounds := atlas.image.Bounds()

	for a := glyphAtlasFirst; a <= glyphAtlasLast; a++ {
		ga := atlas.glyphs[a]
		assert.GreaterOrEqual(t, ga.x, float32(glyphAtlasPadding))
		assert.LessOrEqual(t, ga.x+ga.w, float32(bounds.Dx()-glyphAtlasPadding), "%q fits the image", a)
		assert.LessOrEqual(t, ga.y+ga.h, float32(bounds.Dy()-glyphAtlasPadding), "%q fits the image", a)

		for b := a + 1; b <= glyphAtlasLast; b++ {
			gb := atlas.glyphs[b]
			apart := ga.x+ga.w+glyphAtlasPadding <= gb.x || gb.x+gb.w+glyphAtlasPadding <= ga.x ||
				ga.y+ga.h+glyphAtlasPadding <= gb.y || gb.y+gb.h+glyphAtlasPadding <= ga.y
			assert.True(t, apart, "%q and %q are apart", a, b)
		}
	}
}

func TestSpriteBatchDrawText(t *testing.T) {
	font := newTestFont(t)
	sb := newDrawingBatch()

	sb.DrawText(font, 100, 200, "a b", WithTextColor(Color{1, 0, 0, 0.5}))

	// One rectangle for each letter, and none for the space between them
	vs := batchVertices(t, sb)
	require.Len(t, vs, 8)
	assert.Equal(t, uint32(7), sb.textureID)

	a, _ := font.atlas.glyph('a')
	space, _ := font.atlas.glyph(' ')
	b, _ := font.atlas.glyph('b')

	// The first vertex of a rectangle is its top left corner
	assert.InDelta(t, 100+a.offsetX, vs[0].x, 1e-3)
	assert.InDelta(t, 200+a.offsetY, vs[0].y, 1e-3)
	assert.InDelta(t, 100+a.advance+space.advance+b.offsetX, vs[4].x, 1e-3, "the pen advances past each character")
	assert.InDelta(t, 200+b.offsetY, vs[4].y, 1e-3)

	// It is drawn from the letter's rectangle of the atlas, in the color asked for
	assert.InDelta(t, a.x/font.atlas.uploaded.Width, vs[0].u, 1e-6)
	assert.InDelta(t, a.y/font.atlas.uploaded.Height, vs[0].v, 1e-6)
	for _, v := range vs {
		assert.Equal(t, quantized(Color{1, 0, 0, 0.5}), v.color, "a color is held as four bytes")
	}
}

func TestSpriteBatchDrawTextScale(t *testing.T) {
	font := newTestFont(t)
	a, _ := font.atlas.glyph('a')

	sb := newDrawingBatch()
	sb.DrawText(font, 100, 200, "aa", WithTextScale(0.5))
	vs := batchVertices(t, sb)
	require.Len(t, vs, 8)

	// A scale shrinks the letters toward the pen and the distance between them alike. The
	// second vertex of a rectangle is its top right corner.
	assert.InDelta(t, 100+a.offsetX/2, vs[0].x, 1e-3)
	assert.InDelta(t, 200+a.offsetY/2, vs[0].y, 1e-3)
	assert.InDelta(t, a.w/2, vs[1].x-vs[0].x, 1e-3)
	assert.InDelta(t, a.advance/2, vs[4].x-vs[0].x, 1e-3)
	assert.Equal(t, Black, vs[0].color, "text is black unless a color is given")
}

func TestSpriteBatchDrawTextSkipsUnknownCharacters(t *testing.T) {
	font := newTestFont(t)
	sb := newDrawingBatch()

	sb.DrawText(font, 0, 0, "é\n")
	assert.Empty(t, sb.vertices)
}

func TestSpriteBatchDrawTextDoesNotAllocate(t *testing.T) {
	font := newTestFont(t)
	sb := newDrawingBatch()

	allocs := testing.AllocsPerRun(100, func() {
		sb.vertices = sb.vertices[:0]
		sb.DrawText(font, 10, 20, "W", WithTextScale(0.24), WithTextColor(Black))
	})
	assert.Zero(t, allocs, "a letter is drawn on every npc every frame")
}
