package audio

import "github.com/efritz/lunar-fever/internal/common/math"

// Listener is a place in the world that sounds are heard from. It turns where a sound
// happened into how loud it is and which side it comes from, so that a sound a long way off
// is quiet and one to the left is in the left speaker.
type Listener struct {
	// Position is where the listener is, in world units.
	Position math.Vector

	// Range is how far away a sound is when it can no longer be heard, in world units.
	Range float32

	// PanRange is how far to one side of the listener a sound is when it is heard from that
	// speaker alone, in world units. Nearer than that it is heard from both.
	PanRange float32
}

// Place returns the options for a sound that happened at a position, at the volume it would
// have if it happened at the listener's feet.
//
// A sound is quieter by the square of how much of the range is left, so it falls off quickly
// at first and then lingers, as sound does, and it reaches silence at the range and not
// beyond it.
func (l Listener) Place(source math.Vector, volume float32) Options {
	remaining := l.Closeness(source)
	pan := max(-1, min(1, source.Sub(l.Position).X/l.PanRange))

	return Options{Volume: volume * remaining * remaining, Pan: pan}
}

// Closeness returns how much of the range is left between the listener and a source: one for
// a sound at the listener's feet, and zero at the range and beyond it. It is what a sound that
// changes by more than its volume as it nears, such as its pitch, is worked out from.
func (l Listener) Closeness(source math.Vector) float32 {
	return max(0, 1-source.Sub(l.Position).Len()/l.Range)
}
