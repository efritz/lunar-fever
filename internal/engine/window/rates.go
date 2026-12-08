package window

import (
	"runtime"
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

// Rates is how fast the game was going over the last second: updates and frames a second,
// and how many times the sprite batch sent what it held to the graphics card for each frame
// (rendering.BatchStats), which is how well it is batching. The rest is how the time was
// spread, which an average hides: a hitch is a frame far past the median.
type Rates struct {
	Updates, Frames float64
	DrawsPerFrame   float64

	// Update is the spread of how long an update took, and Frame the spread of the time from
	// one frame to the next, both in milliseconds.
	Update, Frame Spread

	// CPUMs is how long the game's thread worked on average for each frame, in milliseconds: the
	// updates since the last frame and the drawing of this one, and not the wait for the next.
	// GPUMs is how long the graphics card took to draw a frame on average, read a frame or two
	// later so that nothing waits for it, and is negative if no frame of the second was read.
	CPUMs, GPUMs float64

	// GCs is how many collections finished in the second, and GCPauseMs the longest time that
	// one of them stopped the game, in milliseconds: the pause is what a frame feels of it, and
	// the work that runs beside the game is not counted.
	GCs       int
	GCPauseMs float64
}

// Spread says how a set of times in milliseconds was spread: the middle one, the one that 99 in
// 100 are no longer than, and the longest.
type Spread struct {
	Median, P99, Max float64
}

// spreadSamples holds the times of a second until they are reported. It keeps its memory from
// one second to the next.
type spreadSamples struct {
	values []float64
}

func (s *spreadSamples) add(ms float64) {
	s.values = append(s.values, ms)
}

// take returns the spread of what was added, and forgets it. It sorts the times in place.
func (s *spreadSamples) take() Spread {
	n := len(s.values)
	if n == 0 {
		return Spread{}
	}

	slices.Sort(s.values)
	spread := Spread{
		Median: s.values[(n-1)/2],
		P99:    s.values[(99*n+99)/100-1],
		Max:    s.values[n-1],
	}

	s.values = s.values[:0]
	return spread
}

// frameSample is what is known of a frame when it is drawn: how long since the one before, how
// long the game's thread worked, and the time the graphics card took for a frame that was drawn
// before this one, if one could be read.
type frameSample struct {
	intervalMs float64
	cpuMs      float64
	gpuMs      float64
	gpuRead    bool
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

	// updateTimes and frameTimes are the spread of the second, and cpuSince, gpuSince and
	// gpuReads the sums of what the graphics card and the thread took in it.
	updateTimes, frameTimes spreadSamples
	cpuSince, gpuSince      float64
	gpuReads                int

	// readMemStats says what the collector has done, and is runtime.ReadMemStats unless a test
	// says otherwise. gcSeen is how many collections it had counted at the last report.
	readMemStats func(*runtime.MemStats)
	gcSeen       uint32
}

// update counts an update that came elapsedMs after the one before, and took costMs.
func (r *rateReporter) update(elapsedMs int64, costMs float64) {
	r.updates.Add(elapsedMs)
	r.updateTimes.add(costMs)
}

// frame counts a frame that came elapsedMs after the one before, and drew as the stats say.
// It returns the rates, and true, once a second has passed since it last did.
func (r *rateReporter) frame(elapsedMs int64, sample frameSample, drawn rendering.BatchStats) (Rates, bool) {
	r.frames.Add(elapsedMs)
	r.sinceMs += elapsedMs
	r.drawsSince += drawn.Flushes
	r.framesSince++

	r.frameTimes.add(sample.intervalMs)
	r.cpuSince += sample.cpuMs
	if sample.gpuRead {
		r.gpuSince += sample.gpuMs
		r.gpuReads++
	}

	if r.sinceMs < 1000 {
		return Rates{}, false
	}

	rates := Rates{
		Updates:       float64(r.updates.Count()),
		Frames:        float64(r.frames.Count()),
		DrawsPerFrame: float64(r.drawsSince) / float64(r.framesSince),
		Update:        r.updateTimes.take(),
		Frame:         r.frameTimes.take(),
		CPUMs:         r.cpuSince / float64(r.framesSince),
		GPUMs:         -1,
	}
	if r.gpuReads > 0 {
		rates.GPUMs = r.gpuSince / float64(r.gpuReads)
	}

	rates.GCs, rates.GCPauseMs = r.collections()

	r.sinceMs, r.drawsSince, r.framesSince = 0, 0, 0
	r.cpuSince, r.gpuSince, r.gpuReads = 0, 0, 0
	return rates, true
}

// collections returns how many collections of the garbage collector finished since the last
// call, and the longest time that one of them stopped the game. It reads the statistics of the
// runtime, which stops the world for a moment, so it is asked once a second and not for each
// frame. The runtime keeps the pauses of the last 256 collections, which is as many as it can
// say the longest of.
func (r *rateReporter) collections() (count int, longestPauseMs float64) {
	var stats runtime.MemStats
	if r.readMemStats != nil {
		r.readMemStats(&stats)
	} else {
		runtime.ReadMemStats(&stats)
	}

	finished := int(stats.NumGC - r.gcSeen)
	r.gcSeen = stats.NumGC

	var longestNs uint64
	for i := range min(finished, len(stats.PauseNs)) {
		longestNs = max(longestNs, stats.PauseNs[(int(stats.NumGC)+len(stats.PauseNs)-1-i)%len(stats.PauseNs)])
	}

	return finished, float64(longestNs) / 1e6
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
