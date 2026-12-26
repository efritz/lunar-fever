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

func TestGustsComeFasterAndFlecksFlyFasterInTheBlastThanAfterIt(t *testing.T) {
	blast := gustRate(2 * 4)
	spent := gustRate(0.1)
	steady := gustRate(gustFullForce)

	assert.Greater(t, blast, steady, "a spike is gusts beyond the usual")
	assert.Greater(t, steady, spent, "and a spent burst has fewer than the usual")
	assert.InDelta(t, gustRateMost, blast, 0.0001, "though never more than the most")
	assert.InDelta(t, gustRateLeast, spent, 0.0001, "or less than the least")

	fast := flowStrength(math.Vector{X: 8})
	assert.InDelta(t, gustSpeedMost, fast, 0.0001, "flecks fly faster than they did, up to the most")
	assert.Greater(t, fast, flowStrength(math.Vector{X: 2}))
	assert.InDelta(t, 1, flowStrength(math.Vector{X: 2}), 0.0001)
	assert.Less(t, flowStrength(math.Vector{X: 0.1}), float32(0.3), "and slowly in the tail")
}

func TestTheGridKeepsTheGreatestForceOfTheBurstAndGustsBeginLessOftenAsItFalls(t *testing.T) {
	count := func(strength float32) int {
		g, bursts, _ := gustsOf(12)
		force := func(p math.Vector) math.Vector {
			if maps.TileAt(p).Col < 3 {
				return math.Vector{X: strength}
			}

			return math.Vector{}
		}

		g.grid.fill(force, bursts, 16)
		assert.InDelta(t, strength, g.grid.peak, 0.0001)

		// The flecks that begin in ten seconds of a wind held where it is
		var begun int
		for range 625 {
			g.grid.fill(force, bursts, 16)
			g.step(0.016)
			begun += len(g.flecks)
			g.flecks = g.flecks[:0]
		}

		return begun
	}

	assert.Greater(t, count(8), count(2), "the blast has more gusts than the full wind")
	assert.Greater(t, count(2), count(0.4), "and that more than the tail")
}
