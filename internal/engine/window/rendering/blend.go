package rendering

import "github.com/go-gl/gl/all-core/gl"

// BlendMode is how what the batch draws is combined with what is already there.
type BlendMode uint8

const (
	// BlendAlpha lays a sprite over what is under it by its alpha. It is what the batch
	// draws with unless it is told otherwise.
	BlendAlpha BlendMode = iota

	// BlendAdditive adds a sprite's color, scaled by its alpha, to what is under it. Light
	// and glow are drawn this way, and so is anything that is summed into a buffer.
	BlendAdditive

	// BlendOpaque replaces what is under a sprite with it, alpha and all, so that what is
	// drawn is exactly what the sprite and shader say.
	BlendOpaque
)

// apply makes GL blend this way.
func (m BlendMode) apply() {
	switch m {
	case BlendAdditive:
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE)

	case BlendOpaque:
		gl.Disable(gl.BLEND)

	default:
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	}
}
