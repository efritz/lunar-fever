package effects

import (
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

const (
	// dustFadeInSec and dustFadeOutSec are how long a mote takes to appear and to go, in
	// the picture. The world's motes are there from the first step and gone at the last.
	dustFadeInSec  = float32(1.2)
	dustFadeOutSec = float32(2.5)

	// dustAlpha is how much of its color the darkest mote in full air is drawn with.
	dustAlpha = float32(0.85)

	// dustStreakSpeed is how fast a mote is going, in units a second, for it to be drawn as a
	// line along the way it is going and not as a point, and dustStreakSec how long a line of
	// the speed it is going it is: the distance it goes in that time.
	dustStreakSpeed = float32(35)
	dustStreakSec   = float32(0.035)
)

var (
	// dustColor is the color of a mote of dust, which is a darker speck than the floor it
	// hangs over.
	dustColor = rendering.Color{R: 0.36, G: 0.33, B: 0.28}

	// poisonColor is the color of a mote of poison: a sickly green that is plain against
	// the floor.
	poisonColor = rendering.Color{R: 0.35, G: 0.85, B: 0.2}

	// sporeColor is the color of a spore in flight: a pale green, brighter than the poison it
	// becomes, so that the one thing that flies is the one thing that is bright.
	sporeColor = rendering.Color{R: 0.75, G: 1, B: 0.55, A: 1}
)

const (
	// sporeSize is the width of the speck of a spore in units of the world, and sporeTrailSec
	// how long a trail it leaves: the distance it goes in that time. Both are a placeholder.
	sporeSize     = float32(7)
	sporeTrailSec = float32(0.08)
)

// colorOf returns the color that a kind of mote is drawn in.
func colorOf(kind motes.Kind) rendering.Color {
	if kind == motes.Poison {
		return poisonColor
	}

	return dustColor
}

// moteAlpha is how much of its color a mote is drawn with, from zero to one: it fades in as
// it begins and out as it ends, is fainter the more it differs from the darkest, and thinner
// as the air it hangs in is. Poison is drawn at full strength where dust is faint, for it is
// to be seen.
func moteAlpha(m motes.Mote) float32 {
	in := min(1, m.AgeSec/dustFadeInSec)
	out := min(1, max(0, (m.LifeSec-m.AgeSec)/dustFadeOutSec))

	shade := m.Shade
	if m.Kind == motes.Poison {
		shade = 0.6 + 0.4*shade
	}

	return in * out * shade * min(1, m.Air)
}
