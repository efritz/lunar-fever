package rendering

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

// The tests that draw need a GL context, which needs a window. Most places the tests run
// have none (CI without a display, the Claude sandbox), and those tests are skipped there.
//
// A window can only be made on the main thread of the process on macOS, and a test runs on a
// goroutine of its own. So the main goroutine is locked to the main thread and does nothing
// but run what the tests hand it (onMain), while the tests run beside it.

const (
	// glWidth and glHeight are the size of the window the tests draw into, which is also
	// the size of its framebuffer: the window is made without the retina scale.
	glWidth  = 64
	glHeight = 64
)

// glTests is what the main goroutine runs, and the state of the window it made.
var glTests = struct {
	jobs   chan func()
	made   bool
	err    error
	shader *Shader
}{}

func init() {
	runtime.LockOSThread()
}

func TestMain(m *testing.M) {
	glTests.jobs = make(chan func())
	done := make(chan int)

	go func() { done <- m.Run() }()

	for {
		select {
		case job := <-glTests.jobs:
			job()
		case code := <-done:
			os.Exit(code)
		}
	}
}

// onMain runs fn on the main thread, where the GL context is current, and waits for it.
func onMain(fn func()) {
	finished := make(chan struct{})
	glTests.jobs <- func() {
		defer close(finished)
		fn()
	}
	<-finished
}

// withGL runs fn on the main thread with a GL context, drawing to a window of glWidth by
// glHeight cleared to transparent black, or skips the test if the machine has none.
//
// fn fails the test with assert and never with require: require ends the goroutine it is
// called on, which here is the one that runs every test that draws.
func withGL(t *testing.T, fn func(scene *glScene)) {
	t.Helper()

	var skip string
	onMain(func() {
		if !glTests.made {
			glTests.made = true
			glTests.err = makeGLWindow()
		}

		if glTests.err != nil {
			skip = glTests.err.Error()
			return
		}

		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
		gl.Viewport(0, 0, glWidth, glHeight)
		gl.ClearColor(0, 0, 0, 0)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

		batch := NewSpriteBatch(glTests.shader, glWidth, glHeight)
		fn(&glScene{t: t, batch: batch, targets: NewTargetStack(batch, glWidth, glHeight)})
		assert.Equal(t, uint32(gl.NO_ERROR), gl.GetError(), "GL reported an error")
	})

	if skip != "" {
		t.Skip("no GL context: " + skip)
	}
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
	img := ReadPixels(glWidth, glHeight)
	i := img.PixOffset(x, y)

	return [4]uint8{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}
}

// pixelOfCurrent returns the color at a pixel of whatever is drawn into, which is a target of
// the given size, counted from its top left corner.
func (s *glScene) pixelOfCurrent(width, height, x, y int) [4]uint8 {
	img := ReadPixels(width, height)
	i := img.PixOffset(x, y)

	return [4]uint8{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}
}

func makeGLWindow() (err error) {
	defer func() {
		// A machine that cannot do this may panic in the binding rather than say why
		if r := recover(); r != nil {
			err = fmt.Errorf("panicked: %v", r)
		}
	}()

	if err := glfw.Init(); err != nil {
		return err
	}

	glfw.WindowHint(glfw.Visible, glfw.False)
	glfw.WindowHint(glfw.CocoaRetinaFramebuffer, glfw.False)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	window, err := glfw.CreateWindow(glWidth, glHeight, "rendering test", nil, nil)
	if err != nil {
		return err
	}

	window.MakeContextCurrent()
	if err := initOpenGL(glWidth, glHeight); err != nil {
		return err
	}

	shader, err := NewShader(vertexShaderSource, fragmentShaderSource)
	glTests.shader = shader
	return err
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
