package engine

import (
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/engine/game"
	"github.com/efritz/lunar-fever/internal/engine/profiling"
	"github.com/efritz/lunar-fever/internal/engine/telemetry"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.2/glfw"
)

type delegate struct {
	*Context
	initialView func(engineCtx *Context) view.View
	profiler    *profiling.Session
}

type DelegateOption func(*delegate)

func WithInitialView(f func(engineCtx *Context) view.View) DelegateOption {
	return func(d *delegate) { d.initialView = f }
}

func InitGame(opts ...DelegateOption) (*game.Game, error) {
	delegate := &delegate{}
	for _, opt := range opts {
		opt(delegate)
	}

	// Profiling is switched on by environment variables, see the profiling package. It
	// starts first so that it sees everything the game does to start up.
	profilingOpts, err := profiling.OptionsFromEnv()
	if err != nil {
		return nil, err
	}
	profilingOpts.HandleInterrupt = true

	delegate.profiler, err = profiling.Start(profilingOpts)
	if err != nil {
		return nil, err
	}

	game := game.New(delegate)
	engineCtx, err := InitContext(game)
	if err != nil {
		return nil, err
	}

	delegate.Context = engineCtx
	return game, nil
}

func (d *delegate) Init() {
	init := telemetry.Start("init")
	defer init.End()

	d.ViewManager.Add(d.initialView(d.Context))
	d.ViewManager.Init()
}

func (d *delegate) Exit() {
	d.ViewManager.Exit()
	glfw.Terminate()

	if err := d.profiler.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, "profiling:", err)
	}
}

func (d *delegate) Active() bool {
	return true
}

func (d *delegate) Update(elapsedMs int64) {
	if d.Window.ShouldClose() || d.profiler.ShouldStop() {
		d.Game.Stop()
		return
	}

	input := telemetry.Start("input")
	d.Keyboard.Update()
	d.Mouse.Update()
	input.End()

	d.ViewManager.Update(elapsedMs)
}

func (d *delegate) Render(elapsedMs int64) {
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
