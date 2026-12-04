package rendering

import (
	"fmt"

	"github.com/go-gl/gl/all-core/gl"
)

// FloatTexture is a texture that holds two floats for each pixel, to hand a shader a field of
// numbers that changes from frame to frame: a vector for each tile of a map, say. It is made
// empty (all zero) and filled by Update. It is sampled with a blend of the pixels around the
// point, and clamped at its edge, until its texture is told otherwise.
type FloatTexture struct {
	id     uint32
	width  int
	height int
}

// NewFloatTexture returns a texture of the given size in pixels, all zero.
func NewFloatTexture(width, height int) *FloatTexture {
	t := &FloatTexture{width: width, height: height}

	gl.GenTextures(1, &t.id)
	gl.BindTexture(gl.TEXTURE_2D, t.id)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RG32F, int32(width), int32(height), 0, gl.RG, gl.FLOAT, nil)

	texture := t.Texture()
	texture.SetFilter(FilterLinear)
	texture.SetWrap(WrapClamp)

	return t
}

// Width and Height are the size of the texture in pixels.
func (t *FloatTexture) Width() int  { return t.width }
func (t *FloatTexture) Height() int { return t.height }

// Update replaces every pixel with the given values, two for each in rows from the top, so
// that there are two for each of Width times Height.
func (t *FloatTexture) Update(values []float32) error {
	if len(values) != t.width*t.height*2 {
		return fmt.Errorf("a %dx%d float texture holds %d values, not %d", t.width, t.height, t.width*t.height*2, len(values))
	}

	gl.BindTexture(gl.TEXTURE_2D, t.id)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 4)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, int32(t.width), int32(t.height), gl.RG, gl.FLOAT, gl.Ptr(&values[0]))
	return nil
}

// Texture returns the texture to sample, with the first row of values at a vertical
// coordinate of zero.
func (t *FloatTexture) Texture() Texture {
	return NewTexture(t.id, float32(t.width), float32(t.height))
}

// Delete frees the texture. It is not used again.
func (t *FloatTexture) Delete() {
	gl.DeleteTextures(1, &t.id)
}
