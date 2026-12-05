package motes

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
)

const (
	// SporeSpeed is how fast a spore is going as it is launched, in units a second, and
	// SporeDrag how fast it loses it, for each second. With these it goes some six tiles in
	// the time it flies and has slowed to a walk.
	SporeSpeed = float32(480)
	SporeDrag  = float32(0.8)

	// SporeFlightSec is the longest a spore flies. It puffs at the end of that, or where it
	// meets a wall.
	SporeFlightSec = float32(1.2)

	// SporePuffCount is how many motes of poison a spore becomes where it ends.
	SporePuffCount = 30

	// SporeReach is how far ahead of where it is launched from a spore begins, when the way
	// there is clear: the front of a body.
	SporeReach = float32(28)
)

// Spore is a speck in flight. It is not a mote: it hangs in no air, is carried by none, and
// infects nobody, and it is made into a puff of poison where it ends.
type Spore struct {
	Pos, Vel math.Vector

	// AgeSec is how long it has flown.
	AgeSec float32
}

// Spores returns every spore in flight. The slice is the motes' own: it is valid until the
// next Step or Launch, and is not to be changed.
func (m *Motes) Spores() []Spore { return m.spores }

// Launch sends a spore from a point the way a direction points, at SporeSpeed. It begins
// SporeReach ahead of the point if no wall is in the way of that, and at the point if one is.
func (m *Motes) Launch(from, direction math.Vector) {
	direction = direction.Normalize()

	pos := from
	if ahead := from.Add(direction.Muls(SporeReach)); m.mayGo(from, ahead, false) {
		pos = ahead
	}

	m.spores = append(m.spores, Spore{Pos: pos, Vel: direction.Muls(SporeSpeed)})
}

// flySpores moves every spore on by a time, and makes a puff of poison of each one that has
// flown for as long as it does or has met a wall. It is a puff made after every spore has
// moved, as making poison draws on the source of randomness.
func (m *Motes) flySpores(dtSec float32) {
	drag := float32(stdmath.Exp(-float64(SporeDrag * dtSec)))

	var ended []math.Vector
	for i := 0; i < len(m.spores); {
		spore := &m.spores[i]

		spore.AgeSec += dtSec
		spore.Vel = spore.Vel.Muls(drag)

		next := spore.Pos.Add(spore.Vel.Muls(dtSec))
		blocked := !m.mayGo(spore.Pos, next, false)
		if !blocked {
			spore.Pos = next
		}

		if blocked || spore.AgeSec >= SporeFlightSec {
			ended = append(ended, spore.Pos)

			last := len(m.spores) - 1
			m.spores[i] = m.spores[last]
			m.spores = m.spores[:last]
			continue
		}

		i++
	}

	for _, point := range ended {
		m.Emit(Poison, point, SporePuffCount)
	}
}
