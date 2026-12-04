package window

import "github.com/efritz/lunar-fever/internal/engine/window/rendering"

// Rates is how fast the game was going over the last second: updates and frames a second,
// and how many times the sprite batch sent what it held to the graphics card for each frame
// (rendering.BatchStats), which is how well it is batching.
type Rates struct {
	Updates, Frames float64
	DrawsPerFrame   float64
}

// rateReporter counts the updates and frames of the game, and says how fast they went once
// for each second of frames. It is what tells the game's owner the true rate, so that nothing
// has to be drawn to read it. It is used on the game's thread.
type rateReporter struct {
	updates, frames rateWindow

	// sinceMs is how long ago the last report was, and drawsSince and framesSince the draws
	// and frames since then.
	sinceMs     int64
	drawsSince  int
	framesSince int
}

// update counts an update that came elapsedMs after the one before.
func (r *rateReporter) update(elapsedMs int64) {
	r.updates.Add(elapsedMs)
}

// frame counts a frame that came elapsedMs after the one before, and drew as the stats say.
// It returns the rates, and true, once a second has passed since it last did.
func (r *rateReporter) frame(elapsedMs int64, drawn rendering.BatchStats) (Rates, bool) {
	r.frames.Add(elapsedMs)
	r.sinceMs += elapsedMs
	r.drawsSince += drawn.Flushes
	r.framesSince++

	if r.sinceMs < 1000 {
		return Rates{}, false
	}

	rates := Rates{
		Updates:       float64(r.updates.Count()),
		Frames:        float64(r.frames.Count()),
		DrawsPerFrame: float64(r.drawsSince) / float64(r.framesSince),
	}

	r.sinceMs, r.drawsSince, r.framesSince = 0, 0, 0
	return rates, true
}

// rateWindow counts how many times something happened in the last second.
//
// It is added to on every update and every frame, so what it remembers is held in a ring
// that is allocated again only when a second holds more than it ever has.
type rateWindow struct {
	elapsedMss []int64 // a ring: the oldest is at head, and count of them are in use
	head       int
	count      int
	totalMs    int64
}

// Add records one more, elapsedMs after the last, and forgets those more than a second old.
func (w *rateWindow) Add(elapsedMs int64) {
	if w.count == len(w.elapsedMss) {
		w.grow()
	}

	w.elapsedMss[(w.head+w.count)%len(w.elapsedMss)] = elapsedMs
	w.count++
	w.totalMs += elapsedMs

	for w.totalMs > 1000 {
		w.totalMs -= w.elapsedMss[w.head]
		w.head = (w.head + 1) % len(w.elapsedMss)
		w.count--
	}
}

// grow doubles the ring, moving the oldest to its start.
func (w *rateWindow) grow() {
	elapsedMss := make([]int64, max(64, 2*len(w.elapsedMss)))
	n := copy(elapsedMss, w.elapsedMss[w.head:])
	copy(elapsedMss[n:], w.elapsedMss[:w.head])

	w.elapsedMss, w.head = elapsedMss, 0
}

// Count returns how many were recorded in the last second.
func (w *rateWindow) Count() int {
	return w.count
}
