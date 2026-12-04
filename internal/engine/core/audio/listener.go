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
	offset := source.Sub(l.Position)

	remaining := max(0, 1-offset.Len()/l.Range)
	pan := max(-1, min(1, offset.X/l.PanRange))

	return Options{Volume: volume * remaining * remaining, Pan: pan}
}
