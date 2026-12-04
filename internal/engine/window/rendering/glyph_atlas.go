package rendering

import (
	"fmt"
	"image"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

const (
	// glyphAtlasFontSize is the size in pixels the glyphs of an atlas are drawn at. Text
	// drawn at a scale of one is this size.
	glyphAtlasFontSize = 50

	// The atlas holds the printable ASCII characters.
	glyphAtlasFirst = rune(32)
	glyphAtlasLast  = rune(126)

	// glyphAtlasWidth is the width in pixels of the image the glyphs are packed into.
	glyphAtlasWidth = 512

	// glyphAtlasPadding is the number of empty pixels kept around each glyph, so that
	// a glyph drawn smaller or larger than it is stored does not pick up its neighbors.
	glyphAtlasPadding = 2
)

// glyph is where one character is in the image of an atlas, and where it goes relative to
// the pen when it is drawn.
type glyph struct {
	// x, y, w and h are the rectangle of the image the glyph was drawn into. A character
	// with nothing to draw, such as a space, has no width.
	x, y, w, h float32

	// offsetX and offsetY are where the top left of that rectangle goes relative to the pen,
	// which is on the baseline. offsetY is negative for what rises above the baseline.
	offsetX, offsetY float32

	// advance is how far the pen moves to the right for the character that follows.
	advance float32
}

// glyphAtlas is every character of a font drawn once into a single image. Text is drawn
// from it through the sprite batch a rectangle per character, so that a frame's text goes
// to the graphics card in one buffer with the sprites, in the space they are drawn in.
type glyphAtlas struct {
	image  *image.RGBA
	glyphs [glyphAtlasLast + 1]glyph

	// uploaded is the image as a texture. It is made the first time text is drawn, which is
	// the first point at which a GL context is known to exist.
	uploaded *Texture

	// glyphTextures is the part of that texture that each glyph is, worked out once when the
	// texture is known (bake) and not for every letter that is drawn. A glyph with nothing to
	// draw has none.
	glyphTextures [glyphAtlasLast + 1]Texture
	baked         bool
}

// newGlyphAtlas draws the characters of the given TrueType font into an atlas. It needs no
// window.
func newGlyphAtlas(fontBytes []byte) (*glyphAtlas, error) {
	parsed, err := truetype.Parse(fontBytes)
	if err != nil {
		return nil, err
	}

	face := truetype.NewFace(parsed, &truetype.Options{
		Size:    glyphAtlasFontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	defer face.Close()

	var (
		atlas  = &glyphAtlas{}
		penX   = glyphAtlasPadding
		penY   = glyphAtlasPadding
		rowMax = 0
	)

	// Lay the glyphs out in rows from the top, each row as tall as its tallest glyph
	for r := glyphAtlasFirst; r <= glyphAtlasLast; r++ {
		bounds, _, _, advance, ok := face.Glyph(fixed.Point26_6{}, r)
		if !ok {
			return nil, fmt.Errorf("font has no glyph for %q", r)
		}

		w, h := bounds.Dx(), bounds.Dy()
		if penX+w+glyphAtlasPadding > glyphAtlasWidth {
			penX = glyphAtlasPadding
			penY += rowMax + glyphAtlasPadding
			rowMax = 0
		}

		atlas.glyphs[r] = glyph{
			x:       float32(penX),
			y:       float32(penY),
			w:       float32(w),
			h:       float32(h),
			offsetX: float32(bounds.Min.X),
			offsetY: float32(bounds.Min.Y),
			advance: float32(advance) / 64,
		}

		penX += w + glyphAtlasPadding
		rowMax = max(rowMax, h)
	}

	// The image is white throughout and a glyph is its alpha, so that the color text is
	// drawn in tints it as it tints any sprite.
	atlas.image = image.NewRGBA(image.Rect(0, 0, glyphAtlasWidth, penY+rowMax+glyphAtlasPadding))
	for i := 0; i < len(atlas.image.Pix); i += 4 {
		atlas.image.Pix[i+0] = 0xff
		atlas.image.Pix[i+1] = 0xff
		atlas.image.Pix[i+2] = 0xff
	}

	// The face lends out the picture of a glyph only until it draws the next one, so each
	// is drawn again here, now that there is an image of the right size to copy it into.
	for r := glyphAtlasFirst; r <= glyphAtlasLast; r++ {
		g := atlas.glyphs[r]

		bounds, mask, maskp, _, _ := face.Glyph(fixed.Point26_6{}, r)
		for dy := range bounds.Dy() {
			for dx := range bounds.Dx() {
				_, _, _, alpha := mask.At(maskp.X+dx, maskp.Y+dy).RGBA()
				atlas.image.Pix[atlas.image.PixOffset(int(g.x)+dx, int(g.y)+dy)+3] = uint8(alpha >> 8)
			}
		}
	}

	return atlas, nil
}

// glyph returns where the given character is in the atlas, and whether the atlas has it.
func (a *glyphAtlas) glyph(r rune) (glyph, bool) {
	if r < glyphAtlasFirst || r > glyphAtlasLast {
		return glyph{}, false
	}

	return a.glyphs[r], true
}

// placeIn writes the image of the atlas into the space that an atlas kept for it, and draws
// from there from then on. The glyphs keep their places in the image, which a Region of the
// texture is relative to.
func (a *glyphAtlas) placeIn(atlas *Atlas, name string) error {
	bounds := a.image.Bounds()

	texture, err := atlas.place(name, a.image.Pix, bounds.Dx(), bounds.Dy())
	if err != nil {
		return err
	}

	a.uploaded = &texture
	a.baked = false
	return nil
}

// bake works out the texture of each glyph from the texture of the atlas.
func (a *glyphAtlas) bake() {
	for r := glyphAtlasFirst; r <= glyphAtlasLast; r++ {
		if g := a.glyphs[r]; g.w > 0 {
			a.glyphTextures[r] = a.uploaded.Region(g.x, g.y, g.w, g.h)
		}
	}

	a.baked = true
}

// texture returns the image of the atlas as a texture, handing it to the graphics card the
// first time it is asked for.
func (a *glyphAtlas) texture() Texture {
	if a.uploaded == nil {
		texture := uploadTexture(a.image)

		// Text is drawn at many sizes, most of them smaller than the atlas holds it at, so
		// it is smoothed where sprites, which are drawn at the size they are stored, are not.
		texture.SetFilter(FilterLinear)

		a.uploaded = &texture
		a.baked = false
	}

	if !a.baked {
		a.bake()
	}

	return *a.uploaded
}
