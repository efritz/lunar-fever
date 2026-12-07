package motes

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSporeFliesTheWayItWasLaunchedAndSlows(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 1)
	from := maps.TileCenter(2, 1)
	m.Launch(from, math.Vector{X: 1})

	require.Len(t, m.Spores(), 1)
	assert.Equal(t, from.X+SporeReach, m.Spores()[0].Pos.X, "it begins at the front of the body")
	assert.Equal(t, m.Tuning().SporeSpeed, m.Spores()[0].Vel.X)

	m.Step(dt)
	spore := m.Spores()[0]
	assert.Greater(t, spore.Pos.X, from.X+SporeReach)
	assert.Equal(t, from.Y, spore.Pos.Y)
	assert.Less(t, spore.Vel.X, m.Tuning().SporeSpeed, "drag slows it")
	assert.Positive(t, spore.Vel.X)
	assert.Zero(t, m.Count(Poison), "it does not infect on the way")
}

func TestSporePuffsWhereItsFlightEnds(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 2)
	m.Launch(maps.TileCenter(5, 1), math.Vector{X: 1})

	var last math.Vector
	for range 60 * 3 {
		if len(m.Spores()) > 0 {
			last = m.Spores()[0].Pos
		}

		m.Step(dt)
		if len(m.Spores()) == 0 {
			break
		}
	}

	require.Empty(t, m.Spores())
	require.Equal(t, SporePuffCount, m.Count(Poison))

	for _, mote := range m.All() {
		if mote.Kind == Poison {
			assert.Less(t, mote.Pos.Sub(last).Len(), float32(constants.TileSize), "the puff is where the spore ended")
		}
	}
}

func TestSporeStopsAtAWallAndPuffsThere(t *testing.T) {
	// The east side of the column 3 is a wall
	m := started(&testRoom{pressure: 1, wall: 3}, 3)
	m.Launch(maps.TileCenter(5, 1), math.Vector{X: 1})

	for range 60 * 3 {
		m.Step(dt)
	}

	require.Empty(t, m.Spores())
	require.Equal(t, SporePuffCount, m.Count(Poison))

	for _, mote := range m.All() {
		if mote.Kind == Poison {
			assert.Less(t, mote.Pos.X, float32(4*constants.TileSize+constants.TileSize/2), "the puff is at the wall")
		}
	}
}

func TestSporeAgainstAWallBeginsAtTheBody(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: 3}, 4)
	from := math.Vector{X: 4*constants.TileSize - 4, Y: maps.TileCenter(5, 3).Y}
	m.Launch(from, math.Vector{X: 1})

	require.Len(t, m.Spores(), 1)
	assert.Equal(t, from, m.Spores()[0].Pos, "it does not begin through the wall")
}

func TestSporeFlightIsAboutTheSameForAnyStepLength(t *testing.T) {
	var ends []float32
	for _, step := range []float32{1.0 / 120, 1.0 / 20} {
		m := started(&testRoom{pressure: 1, wall: -1}, 5)
		m.Launch(maps.TileCenter(5, 0), math.Vector{X: 1})

		var last float32
		for elapsed := float32(0); elapsed < m.Tuning().SporeFlightSec+0.2 && len(m.Spores()) > 0; elapsed += step {
			last = m.Spores()[0].Pos.X
			m.Step(step)
		}

		ends = append(ends, last)
	}

	assert.InDelta(t, ends[0], ends[1], 25)
}

func TestNoSporeDoesNoWork(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 6)
	m.Step(dt)

	assert.Empty(t, m.Spores())
	assert.Zero(t, m.Count(Poison))
}

func TestSporeFollowsTheTuningAtOnce(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 1)
	m.Tuning().SporeSpeed = 100
	m.Tuning().SporeFlightSec = 0.1
	m.Launch(maps.TileCenter(2, 1), math.Vector{X: 1})
	assert.Equal(t, float32(100), m.Spores()[0].Vel.X)

	for range 60 {
		m.Step(dt)
	}

	assert.Empty(t, m.Spores(), "it flew for the tuned time and no longer")
}
