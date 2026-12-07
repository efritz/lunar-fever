package motes

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
)

// Vent is the two ends of a vent, as points in the world.
type Vent struct {
	Ends [2]math.Vector
}

// carry is a mote that is to be taken out at one end of a vent, and the two ends.
type carry struct {
	index    int
	from, to math.Vector
}

// Carry takes some of the motes that are within reach of a vent end out at its other end, for
// a time. A mote comes out the same distance from the middle of that end as it went in, so
// still in the tile, and goes on outward from the middle with the speed that it had (at least
// the tuning's VentExitSpeed). It is not carried through a wall, since it is taken from one tile and put
// in another and goes by no way between them. Dust and poison both go. A mote is not
// drawn into an end whose room has no air.
func (m *Motes) Carry(vents []Vent, dtSec float32) {
	if len(vents) == 0 || len(m.list) == 0 {
		return
	}

	dtSec = min(dtSec, m.tuning.MaxStepSec)

	// The air may be other than it was when the last step asked
	m.generation++

	moves := m.carrying[:0]
	for _, vent := range vents {
		for end := range 2 {
			here, there := vent.Ends[end], vent.Ends[1-end]

			airHere, airThere := m.pressureAt(here), m.pressureAt(there)
			if airHere <= m.tuning.ThinAir {
				continue
			}

			chance := 1 - float32(stdmath.Exp(-float64(dtSec*m.tuning.VentDrawPerSec*(1+m.tuning.VentSuction*max(0, airHere-airThere)))))

			m.Within(here, m.tuning.VentReach, func(index int) {
				if m.rng.Float32() >= chance || slices.ContainsFunc(moves, func(c carry) bool { return c.index == index }) {
					return
				}

				moves = append(moves, carry{index: index, from: here, to: there})
			})
		}
	}

	m.carrying = moves

	// Moved after all are found, so that a mote that has come out is not found again by the
	// end it came out at, and the grid is as it was while they were found.
	for _, move := range moves {
		mote := &m.list[move.index]

		offset := mote.Pos.Sub(move.from)
		out := offset
		if out.Len() < 0.001 {
			out = math.Vector{X: 2*m.rng.Float32() - 1, Y: 2*m.rng.Float32() - 1}
			if out.Len() < 0.001 {
				out = math.Vector{X: 1}
			}
		}

		mote.Pos = move.to.Add(offset)
		mote.Vel = out.Normalize().Muls(max(mote.Vel.Len(), m.tuning.VentExitSpeed))
	}

	m.gridValid = false
}
