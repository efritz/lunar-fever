package window

import (
	"fmt"
	"os"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/loop"
	"github.com/efritz/lunar-fever/internal/engine/core/profiling"
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/engine/window/audio"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// Config is everything about a game that the engine has to be told.
type Config struct {
	// Window says what the window is called, how large it is, and where the game's art is.
	Window rendering.Config

	// Audio says where the game's sounds are. A game without any is silent.
	Audio audio.Config

	// OnRates, if it is set, is called on the game's thread once for each second of frames,
	// with how fast the game went in it. Nothing is drawn for it, so it is how the true rate
	// is read: a game that draws its own rate is slower for it.
	OnRates func(Rates)
}

// Run opens the window and runs the game until the window is closed or something calls
// Context.Quit or Context.Fail, and returns the error given to Fail. The initial view is
// made once the window exists, from the context every view is given.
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

	engineCtx, err := newContext(config)
	if err != nil {
		return err
	}

	delegate := &windowLoop{Context: engineCtx, initialView: initialView, profiler: profiler, onRates: config.OnRates}
	delegate.loop = loop.New(delegate)
	delegate.loop.Start()

	return engineCtx.Err()
}

// windowLoop is what the loop of the loop package drives when there is a window:
// it reads input, updates and renders the views, and swaps buffers.
type windowLoop struct {
	*Context
	loop        *loop.Game
	initialView func(engineCtx *Context) view.View
	profiler    *profiling.Session

	// onRates is told how fast the game went, and rates counts for it. Neither is used when
	// onRates is nil.
	onRates func(Rates)
	rates   rateReporter

	// gpu times the frames, and the rest is what the thread has spent since the last frame
	// and when that was, which the rates are told of.
	gpu            *gpuTimer
	updateCost     time.Duration
	lastFrameStart time.Time
}

func (l *windowLoop) Init() {
	init := telemetry.Start("init")
	defer init.End()

	l.ViewManager.Add(l.initialView(l.Context))
	l.ViewManager.Init()

	if l.onRates != nil {
		l.gpu = newGPUTimer()
	}
}

func (l *windowLoop) Exit() {
	l.ViewManager.Exit()

	l.AudioContext.Close()

	glfw.Terminate()

	if err := l.profiler.Stop(); err != nil {
		fmt.Fprintln(os.Stderr, "profiling:", err)
	}
}

func (l *windowLoop) Update(elapsedMs int64) {
	if l.shouldStop() {
		l.loop.Stop()
		return
	}

	if l.onRates != nil {
		started := time.Now()
		defer func() {
			cost := time.Since(started)
			l.updateCost += cost
			l.rates.update(elapsedMs, float64(cost)/float64(time.Millisecond))
		}()
	}

	input := telemetry.Start("input")
	l.Keyboard.Update()
	l.Mouse.Update()
	input.End()

	l.ViewManager.Update(elapsedMs)

	// A view that failed has nothing to draw, so the render that would follow this update
	// is not run.
	if l.Err() != nil {
		l.loop.Stop()
	}
}

func (l *windowLoop) shouldStop() bool {
	return l.quit || l.Window.ShouldClose() || l.profiler.ShouldStop()
}

func (l *windowLoop) Render(elapsedMs int64) {
	started := time.Now()

	var gpuMs float64
	var gpuRead bool
	if l.gpu != nil {
		gpuMs, gpuRead = l.gpu.begin()
	}

	clear := telemetry.Start("clear")
	gl.Clear(gl.COLOR_BUFFER_BIT)
	clear.End()

	// The views are rendered with the batch holding what they draw, so that a system that
	// follows another costs nothing if nothing about how it draws has changed. What is held is
	// sent before the frame is counted and swapped.
	l.SpriteBatch.SetDeferred(true)
	l.ViewManager.Render(elapsedMs)
	l.SpriteBatch.Flush()
	l.SpriteBatch.SetDeferred(false)

	if l.gpu != nil {
		l.gpu.end()
	}

	if l.onRates != nil {
		// The thread's share of the frame is the updates since the last one and this drawing,
		// and not the swap and the wait, which are where a frame that is ahead waits
		cpu := l.updateCost + time.Since(started)
		l.updateCost = 0

		interval := float64(elapsedMs)
		if !l.lastFrameStart.IsZero() {
			interval = float64(started.Sub(l.lastFrameStart)) / float64(time.Millisecond)
		}
		l.lastFrameStart = started

		sample := frameSample{intervalMs: interval, cpuMs: float64(cpu) / float64(time.Millisecond), gpuMs: gpuMs, gpuRead: gpuRead}
		if rates, ok := l.rates.frame(elapsedMs, sample, l.SpriteBatch.TakeStats()); ok {
			l.onRates(rates)
		}
	}

	// Vsync is off (rendering.InitContext), so a swap hands the frame over and does not wait
	// for the display.
	swap := telemetry.Start("swap")
	l.Window.SwapBuffers()
	swap.End()

	poll := telemetry.Start("poll")
	glfw.PollEvents()
	poll.End()
}
