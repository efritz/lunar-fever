package engine

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/engine/game"
	"github.com/efritz/lunar-fever/internal/engine/profiling"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/telemetry"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.2/glfw"
)

// Config is everything about a game that the engine has to be told.
type Config struct {
	// Window says what the window is called, how large it is, and where the game's art is.
	Window rendering.Config

	// StepMs is the length in milliseconds of the fixed step the game is updated in.
	StepMs int64
}

// Run opens the window and runs the game until the window is closed or something calls
// Context.Quit. The initial view is made once the window exists, from the context every
// view is given.
//
// Profiling is switched on by environment variables, see the profiling package. It starts
// first so that it sees everything the game does to start up.
func Run(config Config, initialView func(engineCtx *Context) view.View) error {
	profilingOpts, err := profiling.OptionsFromEnv()
	if err != nil {
		return err
	}
	profilingOpts.HandleInterrupt = true

	profiler, err := profiling.Start(profilingOpts)
	if err != nil {
		return err
	}

	engineCtx, err := newContext(config.Window)
	if err != nil {
		return err
	}

	loop := &windowLoop{Context: engineCtx, initialView: initialView, profiler: profiler}
	loop.game = game.New(loop, config.StepMs)
	loop.game.Start()

	return nil
}

// windowLoop is what the fixed-step loop of the game package drives when there is a window:
// it reads input, updates and renders the views, and swaps buffers.
type windowLoop struct {
	*Context
	game        *game.Game
	initialView func(engineCtx *Context) view.View
	profiler    *profiling.Session
}

func (d *windowLoop) Init() {
	init := telemetry.Start("init")
	defer init.End()

	d.ViewManager.Add(d.initialView(d.Context))
	d.ViewManager.Init()
}

func (d *windowLoop) Exit() {
	d.ViewManager.Exit()
	glfw.Terminate()

	if err := d.profiler.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, "profiling:", err)
	}
}

func (d *windowLoop) Update(elapsedMs int64) {
	if d.shouldStop() {
		d.game.Stop()
		return
	}

	input := telemetry.Start("input")
	d.Keyboard.Update()
	d.Mouse.Update()
	input.End()

	d.ViewManager.Update(elapsedMs)
}

func (d *windowLoop) shouldStop() bool {
	return d.quit || d.Window.ShouldClose() || d.profiler.ShouldStop()
}

func (d *windowLoop) Render(elapsedMs int64) {
	clear := telemetry.Start("clear")
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	gl.LoadIdentity()
	clear.End()

	d.ViewManager.Render(elapsedMs)

	// Swapping buffers waits for the display when vsync is on, so time here is time spent
	// waiting rather than working.
	swap := telemetry.Start("swap")
	d.Window.SwapBuffers()
	swap.End()

	poll := telemetry.Start("poll")
	glfw.PollEvents()
	glfw.GetCurrentContext()
	poll.End()
}
