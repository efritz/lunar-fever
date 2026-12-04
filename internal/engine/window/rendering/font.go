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

	texture := font.atlas.texture()
	drawOptions := DrawOptions{Color: options.Color, ScaleX: 1, ScaleY: 1}

	for _, r := range text {
		g, ok := font.atlas.glyph(r)
		if !ok {
			continue
		}

		if g.w > 0 {
			sb.DrawWithOptions(
				texture.Region(g.x, g.y, g.w, g.h),
				x+g.offsetX*options.Scale,
				y+g.offsetY*options.Scale,
				g.w*options.Scale,
				g.h*options.Scale,
				drawOptions,
			)
		}

		x += g.advance * options.Scale
	}
}
