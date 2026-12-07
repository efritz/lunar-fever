package motes

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
)

const (
	// VentReach is how near the middle of a vent end a mote has to be to be drawn into it. It
	// is under half a tile, so a mote within it is in the tile of the end, and what is drawn
	// in has no wall between it and the grate.
	VentReach = float32(24)

	// VentDrawPerSec is how likely, for each second, a mote within reach of a vent end is to
	// be taken out at the other end, when the rooms at the two ends are at one pressure: the
	// air is going nowhere then, and motes wander into a grate and out of the other. Where the
	// room of the end has more air than the other, the chance is multiplied by one more
	// than VentSuction for each unit of the difference, and the other end is not changed: a
	// vent carries motes with the air, and a little against it.
	VentDrawPerSec = float32(1.2)
	VentSuction    = float32(8)

	// VentExitSpeed is the least speed, in units a second, that a mote comes out of a vent
	// end with, turned outward from the middle of the end.
	VentExitSpeed = float32(50)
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
// VentExitSpeed). It is not carried through a wall, since it is taken from one tile and put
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

			chance := 1 - float32(stdmath.Exp(-float64(dtSec*VentDrawPerSec*(1+VentSuction*max(0, airHere-airThere)))))

			m.Within(here, VentReach, func(index int) {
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
		mote.Vel = out.Normalize().Muls(max(mote.Vel.Len(), VentExitSpeed))
	}

	m.gridValid = false
}
