package camera

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

type Camera struct {
	x float32
	y float32
	z float32
	w float32
	h float32

	// offsetX and offsetY displace what the camera shows without moving it (SetOffset).
	offsetX float32
	offsetY float32
}

// NewCamera returns a camera over a window of the given size, showing that much of the
// world from its top left corner.
func NewCamera(width, height float32) *Camera {
	return &Camera{
		z: 1,
		w: width,
		h: height,
	}
}

func (c *Camera) Translate(x, y float32) {
	c.x += x
	c.y += y
}

func (c *Camera) LookAt(x, y float32) {
	c.x = -(x - c.w/2)
	c.y = -(y - c.h/2)
}

// SetOffset displaces what the camera shows by x and y, in the direction Translate moves
// it, in place of any offset set before. The camera itself stays where Translate and LookAt
// put it, and those move it as if there were no offset, so that an effect laid over the
// camera, such as a shake, is gone without trace once the offset is set back to zero.
func (c *Camera) SetOffset(x, y float32) {
	c.offsetX = x
	c.offsetY = y
}

func (c *Camera) Zoom(z float32) {
	c.z = math.Clamp(c.z+z, 0.25, 1.25)
}

// Bounds returns the part of the world that the camera shows.
func (c *Camera) Bounds() math.Rect {
	x := -(c.x + c.offsetX)
	y := -(c.y + c.offsetY)

	if c.z != 1 {
		x += c.w/2 - c.w/2/c.z
		y += c.h/2 - c.h/2/c.z
	}

	return math.Rect{Min: math.Vector{X: x, Y: y}, Max: math.Vector{X: x + c.w/c.z, Y: y + c.h/c.z}}
}

func (c *Camera) ViewMatrix() math.Matrix4f32 {
	return math.IdentityMatrix.Translate(c.w/2, c.h/2).Scale(c.z, c.z, 1).Translate(c.x+c.offsetX-(c.w/2), c.y+c.offsetY-(c.h/2))
}

// Unproject returns the point of the world that is drawn at a point of the window.
func (c *Camera) Unproject(screen math.Vector) math.Vector {
	return math.Vector{X: c.unproject(screen.X, c.x+c.offsetX, c.w), Y: c.unproject(screen.Y, c.y+c.offsetY, c.h)}
}

func (c *Camera) unproject(value, pos, size float32) float32 {
	return value/c.z - ((size + 2*pos*c.z - c.z*size) / (2 * c.z))
}
