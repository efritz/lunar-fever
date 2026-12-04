package rendering

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering/gltest"
	"github.com/go-gl/gl/all-core/gl"
	"github.com/stretchr/testify/assert"
)

// The tests that draw need a GL context, which needs a window: see gltest. They run on the
// main thread, so inside one fail with assert and never with require.

const (
	glWidth  = gltest.Width
	glHeight = gltest.Height
)

func TestMain(m *testing.M) {
	gltest.Main(m)
}

// glTests holds the default shader, which is built once, on the main thread, by the first
// test that draws.
var glTests = struct {
	shader *Shader
	err    error
	made   bool
}{}

// withGL runs fn on the main thread with a GL context, drawing to a window of glWidth by
// glHeight cleared to transparent black, or skips the test if the machine has none.
func withGL(t *testing.T, fn func(scene *glScene)) {
	t.Helper()

	gltest.Run(t, func() {
		if !glTests.made {
			glTests.made = true
			glTests.shader, glTests.err = NewShader(vertexShaderSource, fragmentShaderSource)
		}

		if !assert.NoError(t, glTests.err) {
			return
		}

		batch := NewSpriteBatch(glTests.shader, glWidth, glHeight)
		fn(&glScene{t: t, batch: batch, targets: NewTargetStack(batch, glWidth, glHeight)})
	})
}

// glScene is what a test that draws is given.
type glScene struct {
	t       *testing.T
	batch   *SpriteBatch
	targets *TargetStack
}

// pixel returns the color at a pixel of the window, counted from its top left corner, as
// four values from 0 to 255.
func (s *glScene) pixel(x, y int) [4]uint8 {
	return s.pixelOfCurrent(glWidth, glHeight, x, y)
}

// pixelOfCurrent returns the color at a pixel of whatever is drawn into, which is a target of
// the given size, counted from its top left corner.
func (s *glScene) pixelOfCurrent(width, height, x, y int) [4]uint8 {
	img := ReadPixels(width, height)
	i := img.PixOffset(x, y)

	return [4]uint8{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}
}

func TestInitOpenGLSetsTheViewportAndAlphaBlending(t *testing.T) {
	withGL(t, func(scene *glScene) {
		gl.Viewport(0, 0, 1, 1)
		gl.Disable(gl.BLEND)

		assert.NoError(t, initOpenGL(glWidth, glHeight))

		var viewport [4]int32
		gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
		assert.Equal(t, [4]int32{0, 0, glWidth, glHeight}, viewport)
		assert.True(t, gl.IsEnabled(gl.BLEND))
	})
}

func TestTheFramebufferIsReadTopRowFirst(t *testing.T) {
	withGL(t, func(scene *glScene) {
		scene.batch.Begin()
		// The top left quarter of the window, in the space the batch draws in
		scene.batch.FillRect(0, 0, glWidth/2, glHeight/2, Color{R: 1, G: 0, B: 0, A: 1})
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(4, 4), "top left")
		assert.Equal(t, [4]uint8{0, 0, 0, 0}, scene.pixel(glWidth-4, 4), "top right")
		assert.Equal(t, [4]uint8{0, 0, 0, 0}, scene.pixel(4, glHeight-4), "bottom left")
	})
}
