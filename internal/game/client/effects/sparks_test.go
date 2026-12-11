package effects

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestTheHarderTheBumpTheMoreSparksUpToALimit(t *testing.T) {
	assert.Equal(t, sparksLeast, sparkCount(0.08), "a light bump still makes a few")
	assert.Less(t, sparkCount(0.1), sparkCount(0.2))
	assert.Less(t, sparkCount(0.2), sparkCount(0.33))
	assert.Equal(t, sparksMost, sparkCount(5), "and a very hard one no more than the most")
}

func TestSparksFlyAwayFromWhatWasHitAndGoOut(t *testing.T) {
	s := &Sparks{}
	away := math.Vector{X: -1}

	s.onBumped(world.RoverBumpedEvent{Position: math.Vector{X: 100, Y: 100}, Away: away, Speed: 0.33})
	assert.Len(t, s.sparks, sparkCount(0.33))

	for _, p := range s.sparks {
		assert.Equal(t, math.Vector{X: 100, Y: 100}, p.pos)
		assert.Greater(t, p.vel.Dot(away), float32(0), "away from the thing, within the spread")
		assert.Greater(t, p.life, float32(0))
	}

	harder := &Sparks{}
	harder.onBumped(world.RoverBumpedEvent{Position: math.Vector{}, Away: away, Speed: 0.33})
	softer := &Sparks{}
	softer.onBumped(world.RoverBumpedEvent{Position: math.Vector{}, Away: away, Speed: 0.1})
	fastest := func(sparks []spark) float32 {
		most := float32(0)
		for _, p := range sparks {
			most = max(most, p.vel.Len())
		}

		return most
	}
	assert.Greater(t, fastest(harder.sparks), fastest(softer.sparks), "a harder bump throws them faster")
}

func TestAChargeThrowsSparksAllRound(t *testing.T) {
	s := &Sparks{}
	at := math.Vector{X: 100, Y: 100}

	s.onDetonated(world.ChargeDetonatedEvent{Position: at})
	assert.Len(t, s.sparks, blastSparks)

	var sum math.Vector
	for _, p := range s.sparks {
		assert.Equal(t, at, p.pos)
		assert.Greater(t, p.vel.Len(), float32(0))
		assert.Greater(t, p.life, float32(0))
		sum = sum.Add(p.vel.Divs(p.vel.Len()))
	}
	assert.Less(t, sum.Len(), float32(blastSparks)/2, "not all one way")
}
