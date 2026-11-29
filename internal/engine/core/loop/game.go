package loop

import (
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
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
	updateCarryNs   int64
	nextUpdate      time.Time
	lastRenderNs    int64
	slowUpdates     int
}

// New returns a loop that updates its delegate every stepMs milliseconds.
func New(delegate Delegate, stepMs int64) *Game {
	return &Game{
		slowUpdateThreshold: 20,
		targetElapsedTimeMs: stepMs,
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

	// Once an update has been called, wait until the next one is due.
	if g.hasCalledUpdate {
		if wait := time.Until(g.nextUpdate); wait > 0 {
			sleep := telemetry.Start("sleep")
			time.Sleep(wait)
			sleep.End()
		}
	}

	now := time.Now()
	elapsedMs := g.takeMsSinceLastUpdate(now)
	g.lastUpdateNs = now.UnixNano()
	g.scheduleNextUpdate(now)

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

// scheduleNextUpdate sets when the update after the one beginning now is due. Updates are
// due one step apart on a fixed schedule, not one step after the last one began: a sleep
// wakes late, and measuring each wait from the late wake-up would add that lateness to
// every frame, where the schedule makes the next wait shorter by as much. An update that
// begins after the one following it was already due has fallen off the schedule, which
// starts again from now so that the loop does not run without waiting to catch up.
func (g *Game) scheduleNextUpdate(now time.Time) {
	step := time.Duration(g.targetElapsedTimeMs) * time.Millisecond

	g.nextUpdate = g.nextUpdate.Add(step)
	if g.nextUpdate.Before(now) {
		g.nextUpdate = now.Add(step)
	}
}

func (g *Game) runningSlowly() bool {
	return g.slowUpdates >= g.slowUpdateThreshold
}

// takeMsSinceLastUpdate returns the whole milliseconds between the last update and the one
// beginning now. The part of a millisecond left over is carried into the next call, so
// that the time the delegate is told has passed keeps up with the time that has: updates a
// step apart are seldom a whole number of milliseconds apart, and dropping the remainder
// of each would run the game slow.
func (g *Game) takeMsSinceLastUpdate(now time.Time) int64 {
	if !g.hasCalledUpdate {
		return 0
	}

	elapsedNs := now.UnixNano() - g.lastUpdateNs + g.updateCarryNs
	g.updateCarryNs = elapsedNs % 1e6

	return elapsedNs / 1e6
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
