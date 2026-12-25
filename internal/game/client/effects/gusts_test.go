package effects

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/stretchr/testify/assert"
)

// gustsOf returns gusts over a strip of tiles where the air goes east, under a burst.
func gustsOf(width int) (*Gusts, []*air.Burst, func(math.Vector) math.Vector) {
	g := &Gusts{grid: newFlowGrid(width, 1)}
	force := func(p math.Vector) math.Vector {
		if maps.TileAt(p).Col < 3 {
			return math.Vector{X: 2}
		}

		return math.Vector{}
	}

	return g, []*air.Burst{{Tile: maps.Tile{Row: 0, Col: 2}, Side: maps.EastSide}}, force
}

func TestGustsBeginInBurstsOnTilesWhereTheAirGoes(t *testing.T) {
	g, bursts, force := gustsOf(12)
	g.grid.fill(force, bursts, 16)
	g.step(0.001)

	assert.GreaterOrEqual(t, len(g.flecks), gustMin, "a gust begins with a burst under way")
	for _, f := range g.flecks {
		assert.Greater(t, f.life, float32(0))
		assert.LessOrEqual(t, f.pos.X, maps.TileCenter(0, 7).X+gustRadius, "near where the air goes")
	}

	g, _, force = gustsOf(12)
	g.grid.fill(force, nil, 16)
	g.step(1)
	assert.Empty(t, g.flecks, "and none without one")
}

func TestFlecksAreCarriedAlongTheFlowAndPastTheHoleAndEnd(t *testing.T) {
	g, bursts, force := gustsOf(14)
	g.grid.fill(force, bursts, 16)
	g.flecks = []fleck{{pos: maps.TileCenter(0, 0), life: gustLifeSec}}

	for range 20 {
		g.grid.fill(force, bursts, 16)
		g.step(0.016)
		g.untilGust = 100
	}

	f := g.flecks[0]
	assert.Greater(t, f.vel.X, float32(0), "it goes the way of the air")
	assert.Greater(t, f.pos.X, maps.TileCenter(0, 2).X, "and is carried out past the hole")

	// It is carried until its life is out, and then it is gone
	for range 100 {
		g.step(0.016)
	}
	assert.Empty(t, g.flecks)
}

func TestFlecksFadeInAndOutAndWithTheWind(t *testing.T) {
	f := fleck{life: 1}
	assert.Zero(t, fleckAlpha(f, 1), "nothing as it begins")

	f.age = 0.5
	mid := fleckAlpha(f, 1)
	assert.InDelta(t, gustAlpha, mid, 0.0001)
	assert.InDelta(t, mid/2, fleckAlpha(f, 0.5), 0.0001, "fainter as the wind eases")

	f.age = 0.999
	assert.Less(t, fleckAlpha(f, 1), mid/10, "and nothing at the end")
}

func TestNoNewGustsWhileTheWindDiesAway(t *testing.T) {
	g, bursts, force := gustsOf(12)
	g.grid.fill(force, bursts, 16)
	g.grid.fill(force, nil, 500)

	g.step(1)
	assert.Empty(t, g.flecks)
}
