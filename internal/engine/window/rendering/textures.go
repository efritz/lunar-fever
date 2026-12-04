package rendering

import (
	"image"

	"github.com/go-gl/gl/all-core/gl"
)

// Filter is how a texture is sampled when it is drawn at a size other than its own.
type Filter uint8

const (
	// FilterNearest takes the nearest pixel of the texture, which keeps the edges of a
	// sprite sharp. It is what every texture is loaded with.
	FilterNearest Filter = iota

	// FilterLinear blends the pixels around the point, which smooths what is scaled and is
	// what a texture that holds data to be interpolated wants.
	FilterLinear
)

// Wrap is what a texture gives for a point that is past its edge, which only a draw with
// texture coordinates outside of zero to one has.
type Wrap uint8

const (
	// WrapRepeat tiles the texture. It is what GL does of its own accord.
	WrapRepeat Wrap = iota

	// WrapClamp gives the pixel at the edge, so that a shader that reads a little past the
	// edge of an image gets the image's edge.
	WrapClamp
)

// SetFilter sets how the texture is sampled. It is a property of the image in the graphics
// card, so it holds for every region of the texture and for every copy of this value.
func (t Texture) SetFilter(filter Filter) {
	mode := int32(gl.NEAREST)
	if filter == FilterLinear {
		mode = gl.LINEAR
	}

	gl.BindTexture(gl.TEXTURE_2D, t.ID)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, mode)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, mode)
}

// SetWrap sets what the texture gives past its edge, in both directions. Like SetFilter it
// is a property of the image.
func (t Texture) SetWrap(wrap Wrap) {
	mode := int32(gl.REPEAT)
	if wrap == WrapClamp {
		mode = gl.CLAMP_TO_EDGE
	}

	gl.BindTexture(gl.TEXTURE_2D, t.ID)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, mode)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, mode)
}

// Texture is a rectangle of an image in the graphics card: the whole of it, or a part of it,
// such as a sprite of an atlas.
type Texture struct {
	ID uint32

	// Width and Height are the size in pixels of the whole image, whatever part of it this is.
	Width  float32
	Height float32

	// U1, V1, U2, and V2 are the rectangle of the image that this is, from zero to one.
	U1, V1, U2, V2 float32

	// Pixelated says that the batch is to take each pixel of the sprite from the one texel
	// that it is over, as a nearest filter does, whatever the filter of the image is. It is
	// what lets a sprite and smoothed text share the image of an atlas: the image is smooth,
	// and a sprite is drawn from it as if it were not. A Region keeps it.
	Pixelated bool
}

func NewTexture(id uint32, width, height float32) Texture {
	return Texture{
		ID:     id,
		Width:  width,
		Height: height,
		U1:     0,
		V1:     0,
		U2:     1,
		V2:     1,
	}
}

// Region returns the part of the texture that is width by height pixels, with its top left
// corner x and y pixels from the top left corner of this texture. It is relative to the
// texture it is asked of, which for the whole of an image is to the image, and for a sprite
// of an atlas is to the sprite.
func (t Texture) Region(x, y, width, height float32) Texture {
	left, top := t.U1*t.Width, t.V1*t.Height

	return Texture{
		ID:        t.ID,
		Width:     t.Width,
		Height:    t.Height,
		U1:        (left + x) / t.Width,
		V1:        (top + y) / t.Height,
		U2:        (left + x + width) / t.Width,
		V2:        (top + y + height) / t.Height,
		Pixelated: t.Pixelated,
	}
}

func (t Texture) Equals(other Texture) bool {
	return t.ID == other.ID && t.Width == other.Width && t.Height == other.Height && t.U1 == other.U1 && t.V1 == other.V1 && t.U2 == other.U2 && t.V2 == other.V2 && t.Pixelated == other.Pixelated
}

// BindTexture makes a texture the one that a shader reads from the sampler on a texture unit
// other than zero. Unit 0 is the batch's own: it binds the texture of each sprite there, and
// the sampler `u_texture` reads it. A shader with a sampler of its own is pointed at a unit
// with Shader.SetInt, and the texture is bound before the draw that the batch sends to GL,
// which is at the latest its End.
func BindTexture(unit int, texture Texture) {
	gl.ActiveTexture(uint32(gl.TEXTURE0 + unit))
	gl.BindTexture(gl.TEXTURE_2D, texture.ID)
	gl.ActiveTexture(gl.TEXTURE0)
}

// uploadTexture hands an image to the graphics card.
func uploadTexture(rgba *image.RGBA) Texture {
	var (
		bounds = rgba.Bounds()
		width  = bounds.Dx()
		height = bounds.Dy()
	)

	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)

	gl.TexImage2D(
		gl.TEXTURE_2D,    // target
		0,                // level
		gl.RGBA,          // internal format
		int32(width),     // width
		int32(height),    // height
		0,                // border
		gl.RGBA,          //format
		gl.UNSIGNED_BYTE, // xtype; uint8
		gl.Ptr(rgba.Pix), // pixels
	)

	texture := NewTexture(id, float32(width), float32(height))
	texture.SetFilter(FilterNearest)
	return texture
}
