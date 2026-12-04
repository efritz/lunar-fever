package rendering

// Font is a font that text is drawn in, through the sprite batch (SpriteBatch.DrawText), from
// an atlas of its glyphs. Text is drawn like anything else: between Begin and End, in the
// space the batch is drawing in, with the batch's shader and blend, into whichever target is
// current. A frame's text goes to the graphics card with the sprites around it.
type Font struct {
	atlas *glyphAtlas
}

// LoadFont loads a font by name. It needs no window: the glyphs are drawn into an image now
// and handed to the graphics card the first time text is drawn.
func LoadFont(assets Assets, name string) (*Font, error) {
	fontBytes, err := assets.LoadFont(name)
	if err != nil {
		return nil, err
	}

	atlas, err := newGlyphAtlas(fontBytes)
	if err != nil {
		return nil, err
	}

	return &Font{atlas: atlas}, nil
}

type TextOptions struct {
	Color Color
	Scale float32
}

// TextOptionFunc returns the given options with one of them changed. Like DrawOptionFunc
// it works on values, which keeps the options of each piece of text off the heap.
type TextOptionFunc func(o TextOptions) TextOptions

func WithTextColor(color Color) TextOptionFunc {
	return func(o TextOptions) TextOptions { o.Color = color; return o }
}

func WithTextScale(scale float32) TextOptionFunc {
	return func(o TextOptions) TextOptions { o.Scale = scale; return o }
}

// Width returns the width in pixels of the given text when it is drawn at the given scale:
// how far the pen moves over it. Characters the font's atlas does not hold have none, as
// they are left out when it is drawn.
func (f *Font) Width(text string, scale float32) float32 {
	var width float32

	for _, r := range text {
		if g, ok := f.atlas.glyph(r); ok {
			width += g.advance
		}
	}

	return width * scale
}

// DrawText draws text with the left end of its baseline at (x, y), black and at a scale of
// one unless the options say otherwise. It is drawn as sprites are: between Begin and End,
// in the space the batch is drawing in, so text given the position of something in the
// world stays on it wherever the camera is, and text of the window is drawn with the identity
// matrix. Characters the font's atlas does not hold are left out.
func (sb *SpriteBatch) DrawText(font *Font, x, y float32, text string, optionFns ...TextOptionFunc) {
	options := TextOptions{
		Color: Black,
		Scale: 1,
	}

	for _, fn := range optionFns {
		options = fn(options)
	}

	drawOptions := DrawOptions{Color: options.Color, ScaleX: 1, ScaleY: 1}

	font.eachGlyph(x, y, text, options.Scale, func(glyph Texture, x, y, w, h float32) {
		sb.DrawWithOptions(glyph, x, y, w, h, drawOptions)
	})
}

// eachGlyph lays text out as DrawText does, and calls draw with the texture and the place of
// each rectangle that is to be drawn, in order. A character with nothing to draw is a space
// and a character that is not in the atlas is left out, and neither is drawn.
func (f *Font) eachGlyph(x, y float32, text string, scale float32, draw func(glyph Texture, x, y, w, h float32)) {
	f.atlas.texture() // so that the glyphs have textures

	for _, r := range text {
		g, ok := f.atlas.glyph(r)
		if !ok {
			continue
		}

		if g.w > 0 {
			draw(f.atlas.glyphTextures[r], x+g.offsetX*scale, y+g.offsetY*scale, g.w*scale, g.h*scale)
		}

		x += g.advance * scale
	}
}

// PreparedText is text that is laid out ahead of the frame it is drawn in, for text that stays
// where it is and as it is: a legend, a title, a number that changes once in a while. It is
// the vertices of every letter, which SpriteBatch.DrawPrepared adds to the batch as they are,
// where DrawText looks up and places each letter every time. The vertices are in the space
// that the batch is drawn in, so a piece of text that was laid out for the window is drawn with
// the window's matrix, and one that was laid out for the world with a camera's that has not
// moved.
type PreparedText struct {
	textureID uint32
	vertices  []batchVertex
}

// Prepare lays text out as DrawText would draw it at (x, y) with the same options, once. It needs
// a window, as drawing does: the texture of the glyphs has to be made.
func (f *Font) Prepare(x, y float32, text string, optionFns ...TextOptionFunc) *PreparedText {
	options := TextOptions{
		Color: Black,
		Scale: 1,
	}

	for _, fn := range optionFns {
		options = fn(options)
	}

	prepared := &PreparedText{}
	drawOptions := DrawOptions{Color: options.Color, ScaleX: 1, ScaleY: 1}
	color := packColor(options.Color)

	f.eachGlyph(x, y, text, options.Scale, func(glyph Texture, x, y, w, h float32) {
		prepared.textureID = glyph.ID
		prepared.vertices = appendRect(prepared.vertices, glyph, x, y, w, h, drawOptions, color)
	})

	return prepared
}

// DrawPrepared draws text that was laid out by Font.Prepare, between Begin and End, as if
// DrawText had drawn it where it was prepared to be. It is a copy of its vertices, and costs
// nothing else.
func (sb *SpriteBatch) DrawPrepared(prepared *PreparedText) {
	if !sb.drawing {
		panic("not drawing")
	}

	for rest := prepared.vertices; len(rest) > 0; {
		if prepared.textureID != sb.textureID || len(sb.vertices) == cap(sb.vertices) {
			sb.flush()
		}

		// What fits is a whole number of rectangles, as the buffer's capacity is
		n := min(len(rest), cap(sb.vertices)-len(sb.vertices))
		sb.vertices = append(sb.vertices, rest[:n]...)
		sb.textureID = prepared.textureID
		sb.stats.Sprites += n / int(numVerticesPerRect)

		rest = rest[n:]
	}
}
