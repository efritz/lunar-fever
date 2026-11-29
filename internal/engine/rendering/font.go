package rendering

import (
	"github.com/go-gl/gl/all-core/gl"
	"github.com/nullboundary/glfont"
)

// Font draws text two ways. Printf draws in the space of the window, whatever the sprite
// batch is doing, and is for menus and the rest of the interface. SpriteBatch.DrawText draws
// through the batch from an atlas of the font's glyphs, in the space the batch is drawing
// in, and is for text that belongs to something in the world or that there is much of.
type Font struct {
	font  *glfont.Font
	atlas *glyphAtlas
}

// LoadFont loads a font by name for a window of the given size.
func LoadFont(assets Assets, name string, windowWidth, windowHeight int) (*Font, error) {
	fontBytes, err := assets.LoadFont(name)
	if err != nil {
		return nil, err
	}

	font, err := glfont.LoadFontBytes(fontBytes, 50, windowWidth, windowHeight)
	if err != nil {
		return nil, err
	}

	atlas, err := newGlyphAtlas(fontBytes)
	if err != nil {
		return nil, err
	}

	return &Font{
		font:  font,
		atlas: atlas,
	}, nil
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

// Printf draws text with the left end of its baseline at (x, y) in the window, black and
// at a scale of one unless the options say otherwise.
func (f Font) Printf(x, y float32, text string, optionFns ...TextOptionFunc) {
	options := TextOptions{
		Color: Black,
		Scale: 1,
	}

	for _, fn := range optionFns {
		options = fn(options)
	}

	f.font.SetColor(options.Color.R, options.Color.G, options.Color.B, options.Color.A)
	f.font.Printf(x, y, options.Scale, "%s", text)
	gl.Enable(gl.BLEND)
}

// Width returns the width in pixels of the given text when printed at the given scale.
func (f Font) Width(text string, scale float32) float32 {
	return f.font.Width(scale, "%s", text)
}

// DrawText draws text with the left end of its baseline at (x, y), black and at a scale of
// one unless the options say otherwise. It is drawn as sprites are: between Begin and End,
// in the space the batch is drawing in, so text given the position of something in the
// world stays on it wherever the camera is. Characters the font's atlas does not hold are
// left out.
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
