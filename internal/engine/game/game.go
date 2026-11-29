package game

import (
	"time"

	"github.com/efritz/lunar-fever/internal/engine/telemetry"
)

// Game is a loop that updates its delegate in fixed steps and renders it after each one,
// skipping the render while updates are not keeping up.
type Game struct {
	slowUpdateThreshold int
	targetElapsedTimeMs int64
	delegate            Delegate

	isStarted       bool
	isRunning       bool
	hasCalledUpdate bool
	hasCalledRender bool
	lastUpdateNs    int64
	lastRenderNs    int64
	slowUpdates     int
}

// TargetElapsedTimeMs is the length of the fixed step the game is updated in.
const TargetElapsedTimeMs = int64(1000 / 120)

func New(delegate Delegate) *Game {
	return &Game{
		slowUpdateThreshold: 20,
		targetElapsedTimeMs: TargetElapsedTimeMs,
		delegate:            delegate,
	}
}

// Start runs the loop until Stop is called, which the delegate does from inside Update.
func (g *Game) Start() {
	if g.isStarted {
		panic("illegal state")
	}

	g.isStarted = true
	g.isRunning = true

	g.delegate.Init()

	for g.isRunning {
		g.tick()
	}

	g.delegate.Exit()
}

func (g *Game) Stop() {
	if !g.isStarted {
		panic("illegal state")
	}

	g.isRunning = false
}

func (g *Game) tick() {
	frame := telemetry.Start("frame")
	defer frame.End()

	// Once an update has been called, wait until targetElapsedTime has passed before calling
	// the next one.
	if g.hasCalledUpdate {
		if elapsed := g.getMsSinceLastUpdate(); elapsed < g.targetElapsedTimeMs {
			sleep := telemetry.Start("sleep")
			time.Sleep(time.Duration(g.targetElapsedTimeMs-elapsed) * time.Millisecond)
			sleep.End()
		}
	}

	elapsedMs := g.getMsSinceLastUpdate()
	g.lastUpdateNs = time.Now().UnixNano()

	update := telemetry.Start("update")
	g.delegate.Update(elapsedMs)
	update.End()
	g.hasCalledUpdate = true

	if !g.isRunning {
		return
	}

	// Count the consecutive updates that took longer than targetElapsedTime. Once there are
	// slowUpdateThreshold of them the loop is consistently behind, and it stops rendering
	// until an update is on time again.
	if g.getMsSinceLastUpdate() > g.targetElapsedTimeMs {
		g.slowUpdates++
	} else {
		g.slowUpdates = 0
	}

	if g.runningSlowly() {
		return
	}

	elapsedMs = g.getMsSinceLastRender()
	g.lastRenderNs = time.Now().UnixNano()

	render := telemetry.Start("render")
	g.delegate.Render(elapsedMs)
	render.End()
	g.hasCalledRender = true
}

func (g *Game) runningSlowly() bool {
	return g.slowUpdates >= g.slowUpdateThreshold
}

func (g *Game) getMsSinceLastUpdate() int64 {
	if !g.hasCalledUpdate {
		return 0
	}

	return (time.Now().UnixNano() - g.lastUpdateNs) / 1e6
}

func (g *Game) getMsSinceLastRender() int64 {
	if !g.hasCalledRender {
		return 0
	}

	return (time.Now().UnixNano() - g.lastRenderNs) / 1e6
}
