package rendering

// FrameQueue plays a list of frames one after another, a fixed time apart. It is the part of
// an animation that is the same for every sprite: what decides which frames to play is up to
// whatever owns the queue.
type FrameQueue struct {
	// IntervalMs is how long each frame is shown.
	IntervalMs float32

	timerMs float32
	frames  []Texture
}

func NewFrameQueue(intervalMs float32) *FrameQueue {
	return &FrameQueue{IntervalMs: intervalMs}
}

// Reset drops the frames that have not been shown.
func (q *FrameQueue) Reset() {
	q.timerMs = 0
	q.frames = nil
}

// Load replaces the frames to show. The first of them is due on the next call to Next.
func (q *FrameQueue) Load(frames []Texture) {
	q.timerMs = q.IntervalMs
	q.frames = frames
}

func (q *FrameQueue) Empty() bool {
	return len(q.frames) == 0
}

// Next counts the time since the last call and returns the next frame once it is due. The
// flag is false while the frame being shown should stay, and when there are none left.
func (q *FrameQueue) Next(elapsedMs int64) (Texture, bool) {
	if q.Empty() {
		return Texture{}, false
	}

	q.timerMs += float32(elapsedMs)
	if q.timerMs < q.IntervalMs {
		return Texture{}, false
	}

	q.timerMs -= q.IntervalMs
	frame := q.frames[0]
	q.frames = q.frames[1:]
	return frame, true
}
