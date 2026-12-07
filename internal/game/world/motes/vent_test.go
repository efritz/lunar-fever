package motes

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ventTiles are the tiles of the two ends of the vent of these tests.
var (
	ventTileA = maps.Tile{Row: 2, Col: 2}
	ventTileB = maps.Tile{Row: 7, Col: 7}

	testVent = []Vent{{Ends: [2]math.Vector{maps.TileCenter(ventTileA.Row, ventTileA.Col), maps.TileCenter(ventTileB.Row, ventTileB.Col)}}}
)

// nearEnd counts the motes in a tile.
func nearEnd(m *Motes, tile maps.Tile) int {
	n := 0
	for _, mote := range m.list {
		if maps.TileAt(mote.Pos) == tile {
			n++
		}
	}

	return n
}

func TestAMoteAtAVentEndComesOutOfTheOtherAndGoesOutward(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	start := maps.TileCenter(ventTileA.Row, ventTileA.Col).Add(math.Vector{X: 10, Y: -6})
	m := started(room, 1, Mote{Kind: Poison, Pos: start, LifeSec: 100})

	for range 600 {
		m.Carry(testVent, dt)
		if maps.TileAt(m.list[0].Pos) == ventTileB {
			break
		}
	}

	mote := m.list[0]
	require.Equal(t, ventTileB, maps.TileAt(mote.Pos), "taken out at the other end")
	assert.Equal(t, Poison, mote.Kind)
	assert.InDelta(t, 1, mote.Pos.Sub(maps.TileCenter(ventTileB.Row, ventTileB.Col)).Normalize().Dot(mote.Vel.Normalize()), 0.001, "outward")
	assert.GreaterOrEqual(t, mote.Vel.Len(), m.Tuning().VentExitSpeed-0.001)
	assert.Equal(t, 1, m.Count(Poison))
}

func TestAMoteOutOfReachOfTheEndsIsLeftAlone(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}

	// In the next tile, which is at least a half of one from the middle of the end, and so
	// past the reach: nothing is carried through a wall by being near a vent
	next := maps.TileCenter(ventTileA.Row, ventTileA.Col+1).Add(math.Vector{X: -31})
	m := started(room, 1, Mote{Pos: next, LifeSec: 100})

	for range 600 {
		m.Carry(testVent, dt)
	}

	assert.Equal(t, next, m.list[0].Pos)
}

func TestMotesPassAVentWithAndWithoutADifferenceInAir(t *testing.T) {
	crossed := func(here, there float32) int {
		room := &testRoom{wall: -1}
		atmosphere := room.atmosphere()

		// The end at tile B is in a room of its own, so that the two ends are at pressures
		// of their own
		atmosphere.Room = func(p math.Vector) int {
			if maps.TileAt(p) == ventTileB {
				return 2
			}

			return 1
		}
		atmosphere.Pressure = func(room int) float32 {
			if room == 2 {
				return there
			}

			return here
		}

		m := New(atmosphere, newMotes(room, 1).rng, mapTiles, mapTiles, tuned())
		m.filled = true

		for range 40 {
			m.add(Mote{Pos: maps.TileCenter(ventTileA.Row, ventTileA.Col).Add(math.Vector{X: 8}), LifeSec: 100})
		}

		for range 30 {
			m.Carry(testVent, dt)
		}

		return nearEnd(m, ventTileB)
	}

	level := crossed(1, 1)
	assert.Positive(t, level, "a vent between rooms at one pressure still passes motes")
	assert.Greater(t, crossed(1, 0.5), level, "more with the air than without")
	assert.Zero(t, crossed(0, 1), "none is drawn from a room with no air")
}

func TestCarryIsTheSameOnEveryRunOfASeed(t *testing.T) {
	run := func() []Mote {
		room := &testRoom{pressure: 1, wall: -1}
		m := started(room, 7)
		for range 30 {
			m.add(Mote{Pos: maps.TileCenter(ventTileA.Row, ventTileA.Col).Add(math.Vector{X: 5}), LifeSec: 100})
			m.add(Mote{Pos: maps.TileCenter(ventTileB.Row, ventTileB.Col).Add(math.Vector{Y: 5}), LifeSec: 100})
		}
		for range 120 {
			m.Carry(testVent, dt)
			m.Step(dt)
		}

		return append([]Mote(nil), m.list...)
	}

	assert.Equal(t, run(), run())
}

func TestVentReachFollowsTheTuning(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	start := maps.TileCenter(ventTileA.Row, ventTileA.Col).Add(math.Vector{X: 10, Y: -6})
	m := started(room, 1, Mote{Kind: Poison, Pos: start, LifeSec: 100})
	m.Tuning().VentReach = 1

	for range 600 {
		m.Carry(testVent, dt)
	}

	assert.Equal(t, ventTileA, maps.TileAt(m.list[0].Pos), "a mote out of the tuned reach is never drawn in")
}
