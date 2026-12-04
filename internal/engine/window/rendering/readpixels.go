package rendering

import (
	"image"

	"github.com/go-gl/gl/all-core/gl"
)

// Screenshot returns what the window shows, as it is drawn so far this frame: the back
// buffer before the swap, at the size of the framebuffer.
func (c *Context) Screenshot() *image.RGBA {
	c.SpriteBatch.Flush()

	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, 0)
	gl.ReadBuffer(gl.BACK)

	return ReadPixels(c.FramebufferWidth, c.FramebufferHeight)
}

// ReadPixels returns the pixels of the framebuffer that is bound for reading, from its
// bottom left corner, as an image with its top row first. It waits for the graphics card
// to finish drawing, so it is for tests and for a screenshot, and not for a frame.
func ReadPixels(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
	gl.ReadPixels(0, 0, int32(width), int32(height), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(img.Pix))

	flipRows(img.Pix, img.Stride, height)
	return img
}

// ReadPixelsFloat returns the pixels of the framebuffer that is bound for reading as four
// floats each, red first, with the top row first. It is the way to see what a target of
// floats holds, which ReadPixels cuts to the range of a byte.
func ReadPixelsFloat(width, height int) []float32 {
	pix := make([]float32, width*height*4)

	gl.PixelStorei(gl.PACK_ALIGNMENT, 4)
	gl.ReadPixels(0, 0, int32(width), int32(height), gl.RGBA, gl.FLOAT, gl.Ptr(pix))

	flipRows(pix, width*4, height)
	return pix
}

// flipRows turns an image upside down in place. GL reads from the bottom row up, and an
// image is read from the top.
func flipRows[T any](pix []T, stride, height int) {
	row := make([]T, stride)

	for top, bottom := 0, height-1; top < bottom; top, bottom = top+1, bottom-1 {
		a, b := pix[top*stride:(top+1)*stride], pix[bottom*stride:(bottom+1)*stride]
		copy(row, a)
		copy(a, b)
		copy(b, row)
	}
}
