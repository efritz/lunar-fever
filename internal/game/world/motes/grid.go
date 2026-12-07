package motes

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// cellOf returns the index of the cell of the grid that a point is in: that of its tile, or
// of the nearest tile of the map for a point past its edge.
func (m *Motes) cellOf(point math.Vector) int {
	tile := maps.TileAt(point)
	row := min(max(tile.Row, 0), m.height-1)
	col := min(max(tile.Col, 0), m.width-1)

	return row*m.width + col
}

// buildGrid lists the motes by tile again if the list has changed since it was last built,
// with a count of each tile and then a place in one slice for each: it allocates only when
// there are more motes than it has held, or a larger map.
func (m *Motes) buildGrid() {
	if m.gridValid || m.width <= 0 || m.height <= 0 {
		return
	}

	m.gridValid = true

	cells := m.width * m.height
	if len(m.cellStart) != cells+1 {
		m.cellStart = make([]int32, cells+1)
	} else {
		clear(m.cellStart)
	}

	for i := range m.list {
		m.cellStart[m.cellOf(m.list[i].Pos)+1]++
	}

	for c := 1; c <= cells; c++ {
		m.cellStart[c] += m.cellStart[c-1]
	}

	if cap(m.cellMotes) < len(m.list) {
		m.cellMotes = make([]int32, len(m.list), len(m.list)*2)
	}
	m.cellMotes = m.cellMotes[:len(m.list)]

	// The start of each cell is moved on as its motes are put in, then moved back
	for i := range m.list {
		c := m.cellOf(m.list[i].Pos)
		m.cellMotes[m.cellStart[c]] = int32(i)
		m.cellStart[c]++
	}

	for c := cells; c > 0; c-- {
		m.cellStart[c] = m.cellStart[c-1]
	}
	m.cellStart[0] = 0
}

// Within calls visit with the index in All of each mote whose middle is less than a radius
// from a point. It finds them through a grid of the motes by tile, and not by measuring all of them, so it costs in proportion to
// the tiles that the circle touches and the motes in them.
//
// visit may change a mote but not the list: nothing is made or removed while it is called.
// Motes are visited tile by tile, in the order they were put in a tile, so for one list the
// order is always the same.
func (m *Motes) Within(point math.Vector, radius float32, visit func(index int)) {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	m.buildGrid()

	first := maps.TileAt(math.Vector{X: point.X - radius, Y: point.Y - radius})
	last := maps.TileAt(math.Vector{X: point.X + radius, Y: point.Y + radius})

	rowStart, rowEnd := max(first.Row, 0), min(last.Row, m.height-1)
	colStart, colEnd := max(first.Col, 0), min(last.Col, m.width-1)
	reach := radius * radius

	for row := rowStart; row <= rowEnd; row++ {
		for col := colStart; col <= colEnd; col++ {
			cell := row*m.width + col

			for _, index := range m.cellMotes[m.cellStart[cell]:m.cellStart[cell+1]] {
				away := m.list[index].Pos.Sub(point)
				if away.X*away.X+away.Y*away.Y < reach {
					visit(int(index))
				}
			}
		}
	}
}

// Disturber is a body that stirs the motes as it moves: where it is, how fast it is going in
// units a second, and how far from its middle the motes are stirred.
type Disturber struct {
	Pos, Vel math.Vector
	Radius   float32
}

// DisturberOf returns the disturber that a body makes, given where its middle is, how fast it
// goes in units a second, and the size of its bounds: it stirs the motes as far from it as
// that size and Tuning.WakeReach more.
func (m *Motes) DisturberOf(pos, vel math.Vector, width, height float32) Disturber {
	return Disturber{Pos: pos, Vel: vel, Radius: max(width, height)/2 + m.tuning.WakeReach}
}

// Disturb drags and pushes the motes round every body that is moving, for a time, so that
// they are seen to part for whoever walks through them and to trail behind them. Motes nearer
// a body are moved more, and by the square of how near.
func (m *Motes) Disturb(dtSec float32, bodies []Disturber) {
	dtSec = min(dtSec, m.tuning.MaxStepSec)

	for _, b := range bodies {
		speed := b.Vel.Len()
		if speed < m.tuning.WakeSpeed {
			continue
		}

		m.Within(b.Pos, b.Radius, func(index int) {
			mote := &m.list[index]

			away := mote.Pos.Sub(b.Pos)
			distance := away.Len()

			near := 1 - distance/b.Radius
			near *= near

			// Along with the body, and out of its way
			mote.Vel = mote.Vel.Add(b.Vel.Muls(m.tuning.WakeDrag).Sub(mote.Vel).Muls(min(1, m.tuning.WakeRelax*dtSec*near)))
			if distance > 0.001 {
				mote.Vel = mote.Vel.Add(away.Muls(speed * m.tuning.WakeSpread * m.tuning.WakeRelax * dtSec * near / distance))
			}

			mote.Vel = mote.Vel.ClampLen(m.tuning.WindMax)
		})
	}
}
