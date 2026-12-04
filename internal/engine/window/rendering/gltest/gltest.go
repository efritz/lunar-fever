// Package gltest gives the tests of a package that draws a GL context to draw in, where the
// machine has one, and skips them where it has none (CI without a display).
//
// A window can only be made on the main thread of the process on macOS, and a test runs on a
// goroutine of its own. So the main goroutine is locked to the main thread and does nothing
// but run what the tests hand it, while the tests run beside it. A package with such tests
// calls Main from its TestMain, and each test draws inside Run.
//
// It knows nothing of the rendering package, so that the tests of that package can use it.
package gltest

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const (
	// Width and Height are the size of the window that tests draw into, which is also the
	// size of its framebuffer: the window is made without the retina scale.
	Width  = 64
	Height = 64
)

// state is what the main goroutine runs and what it made. Only that goroutine, which Run
// reaches through jobs, reads or writes the window.
var state = struct {
	jobs chan func()
	made bool
	err  error
}{}

func init() {
	// init runs on the main goroutine, which is then held to the main thread.
	runtime.LockOSThread()
}

// Main runs the tests of a package, for its TestMain. It does not return.
func Main(m *testing.M) {
	state.jobs = make(chan func())
	done := make(chan int)

	go func() { done <- m.Run() }()

	for {
		select {
		case job := <-state.jobs:
			job()
		case code := <-done:
			os.Exit(code)
		}
	}
}

// Run calls fn on the main thread with a GL context, drawing to a window of Width by Height
// that is cleared to transparent black and blends by alpha, or skips the test if the
// machine has no context. The test fails if GL reported an error by the time fn returns.
//
// fn fails the test with assert and never with require: require ends the goroutine it is
// called on, which here is the one that runs every test that draws.
func Run(t *testing.T, fn func()) {
	t.Helper()

	var skip string
	onMain(func() {
		if !state.made {
			state.made = true
			state.err = makeWindow()
		}

		if state.err != nil {
			skip = state.err.Error()
			return
		}

		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
		gl.Viewport(0, 0, Width, Height)
		gl.ClearColor(0, 0, 0, 0)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

		fn()

		if code := gl.GetError(); code != gl.NO_ERROR {
			t.Errorf("GL reported an error: 0x%x", code)
		}
	})

	if skip != "" {
		t.Skip("no GL context: " + skip)
	}
}

// onMain runs fn on the main thread and waits for it.
func onMain(fn func()) {
	finished := make(chan struct{})
	state.jobs <- func() {
		defer close(finished)
		fn()
	}
	<-finished
}

func makeWindow() (err error) {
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

	window, err := glfw.CreateWindow(Width, Height, "gl test", nil, nil)
	if err != nil {
		return err
	}

	window.MakeContextCurrent()
	return gl.Init()
}
