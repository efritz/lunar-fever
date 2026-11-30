package loop

import (
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

// Game is a loop that updates its delegate and then renders it, over and over, as fast as
// it can. There is no step: an update begins as soon as the render before it is done, and
// is told how long it has been since the update before it began.
//
// Time is told in whole milliseconds, so the one wait in the loop is for the first whole
// millisecond: an update is not begun until there is at least one to tell it of.
type Game struct {
	delegate Delegate

	isStarted       bool
	isRunning       bool
	hasCalledUpdate bool
	hasCalledRender bool
	lastUpdate      time.Time
	updateCarry     time.Duration
	lastRender      time.Time
	renderCarry     time.Duration
}

// New returns a loop that updates and renders its delegate.
func New(delegate Delegate) *Game {
	return &Game{delegate: delegate}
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

	now := time.Now()
	if wait := g.untilWholeMs(now); wait > 0 {
		sleep := telemetry.Start("sleep")
		time.Sleep(wait)
		sleep.End()

		now = time.Now()
	}

	elapsedMs := g.takeMsSinceLastUpdate(now)
	g.lastUpdate = now

	update := telemetry.Start("update")
	g.delegate.Update(elapsedMs)
	update.End()
	g.hasCalledUpdate = true

	if !g.isRunning {
		return
	}

	now = time.Now()
	elapsedMs = g.takeMsSinceLastRender(now)
	g.lastRender = now

	render := telemetry.Start("render")
	g.delegate.Render(elapsedMs)
	render.End()
	g.hasCalledRender = true
}

// untilWholeMs returns how long it is from now until an update could be told of a whole
// millisecond, which is no time at all once one has passed, and before the first update.
//
// An update told of no time would move nothing and still cost a pass over the world, and
// a loop faster than a thousand updates a second would make mostly those. The time is
// only ever told in whole milliseconds, so waiting for one loses nothing that an update
// could have used.
func (g *Game) untilWholeMs(now time.Time) time.Duration {
	if !g.hasCalledUpdate {
		return 0
	}

	return max(0, time.Millisecond-(now.Sub(g.lastUpdate)+g.updateCarry))
}

// takeMsSinceLastUpdate returns the whole milliseconds between the last update and the one
// beginning now. The part of a millisecond left over is carried into the next call, so
// that the time the delegate is told has passed keeps up with the time that has: updates
// are seldom a whole number of milliseconds apart, and with a millisecond or two between
// them, dropping the remainder of each would run the game at half its speed.
func (g *Game) takeMsSinceLastUpdate(now time.Time) int64 {
	if !g.hasCalledUpdate {
		return 0
	}

	return takeMs(now.Sub(g.lastUpdate), &g.updateCarry)
}

// takeMsSinceLastRender is takeMsSinceLastUpdate for renders, which keep a remainder of
// their own: what is drawn is animated by the time it is told.
func (g *Game) takeMsSinceLastRender(now time.Time) int64 {
	if !g.hasCalledRender {
		return 0
	}

	return takeMs(now.Sub(g.lastRender), &g.renderCarry)
}

// takeMs returns the whole milliseconds in elapsed and what was carried, and carries what
// is left over.
func takeMs(elapsed time.Duration, carry *time.Duration) int64 {
	elapsed += *carry
	*carry = elapsed % time.Millisecond

	return int64(elapsed / time.Millisecond)
}
