package effects

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/stretchr/testify/assert"
)

func TestAMoteFadesInAndOutAndWithTheAir(t *testing.T) {
	m := motes.Mote{LifeSec: 10, Shade: 1, Air: 1}

	m.AgeSec = 0
	assert.Zero(t, moteAlpha(m), "it is not there when it begins")
	m.AgeSec = dustFadeInSec / 2
	assert.InDelta(t, 0.5, moteAlpha(m), 0.01)
	m.AgeSec = 5
	assert.InDelta(t, 1, moteAlpha(m), 0.01)
	m.AgeSec = 10 - dustFadeOutSec/2
	assert.InDelta(t, 0.5, moteAlpha(m), 0.01)
	m.AgeSec = 10
	assert.Zero(t, moteAlpha(m), "or when it ends")

	m.AgeSec = 5
	m.Air = 0.25
	assert.InDelta(t, 0.25, moteAlpha(m), 0.01, "the thinner the air the fainter")
	m.Air, m.Shade = 1, 0.5
	assert.InDelta(t, 0.5, moteAlpha(m), 0.01)
}

func TestPoisonIsFainterNowhereThanDustOfTheSameShade(t *testing.T) {
	dust := motes.Mote{Kind: motes.Dust, LifeSec: 10, AgeSec: 5, Shade: 0.4, Air: 1}
	poison := dust
	poison.Kind = motes.Poison

	assert.Greater(t, moteAlpha(poison), moteAlpha(dust), "poison is to be seen")
	assert.LessOrEqual(t, moteAlpha(poison), float32(1))
	assert.NotEqual(t, colorOf(motes.Dust), colorOf(motes.Poison), "and is a color of its own")
}

func TestASporeIsBrighterThanThePoisonItBecomes(t *testing.T) {
	assert.Greater(t, sporeColor.G+sporeColor.R, colorOf(motes.Poison).G+colorOf(motes.Poison).R)
	assert.Equal(t, float32(1), sporeColor.A, "and is not faded")
}
