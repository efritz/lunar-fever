package rendering

import (
	"unsafe"

	"github.com/go-gl/gl/all-core/gl"
)

const (
	null          = "\x00"
	attrPosition  = "Position" + null
	attrTextCoord = "TexCoord" + null
	attrColor     = "Color" + null
	attrSnap      = "Snap" + null
)

// batchVertex is a corner of a rectangle as the batch holds it, and as GL is given it: 24
// bytes, where the color of a corner is four bytes and not four floats.
type batchVertex struct {
	x, y float32 // where the corner is, in the space the batch draws in
	u, v float32 // where in the texture, from zero to one

	// color is the color as four bytes, red first in memory (packColor), each from zero (none)
	// to 255 (all), which a shader reads as from zero to one.
	color uint32

	// snap is one for a sprite that is drawn from the texel it is over (Texture.Pixelated),
	// and zero for one that is sampled as the texture says. It is a number of four bytes
	// of which GL reads the first.
	snap uint32
}

// vertexSize is the size of a batchVertex in bytes, which is the stride of the buffer.
const vertexSize = int32(unsafe.Sizeof(batchVertex{}))

// vertexAttributes is how GL is told to read a batchVertex: each in a location of the program
// under its name, of so many values of a kind, and where in the vertex it begins. A color is
// bytes that become from zero to one on the way in, and a snap is the number of a byte.
var vertexAttributes = []struct {
	location   uint32
	name       string
	numValues  int32
	kind       uint32
	normalized bool
	offset     uintptr
}{
	{location: 0, name: attrPosition, numValues: 2, kind: gl.FLOAT, offset: unsafe.Offsetof(batchVertex{}.x)},
	{location: 1, name: attrTextCoord, numValues: 2, kind: gl.FLOAT, offset: unsafe.Offsetof(batchVertex{}.u)},
	{location: 2, name: attrColor, numValues: 4, kind: gl.UNSIGNED_BYTE, normalized: true, offset: unsafe.Offsetof(batchVertex{}.color)},
	{location: 3, name: attrSnap, numValues: 1, kind: gl.UNSIGNED_BYTE, offset: unsafe.Offsetof(batchVertex{}.snap)},
}

// colorByte is a color value from zero to one as a byte, to the nearest, and held to the
// range of a byte. It is done for every color of every rectangle, so the common case, a value
// in the range, is one comparison: the builtins min and max would take care of a NaN, which
// costs more than all the rest.
func colorByte(value float32) uint8 {
	switch {
	case value >= 0 && value <= 1:
		return uint8(value*255 + 0.5)
	case value > 1:
		return 255
	default:
		return 0
	}
}

// packColor returns a color as four bytes, in a number whose first byte in memory is red, which
// is what GL reads a color of four bytes as: that is so on every machine with the least
// significant byte first, which is every one the game runs on.
func packColor(c Color) uint32 {
	return uint32(colorByte(c.R)) | uint32(colorByte(c.G))<<8 | uint32(colorByte(c.B))<<16 | uint32(colorByte(c.A))<<24
}
