package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestTheMarkOfASuspicionIsNothingBelowWaryAndFillsWithTheLevel(t *testing.T) {
	tuning := world.DefaultSuspicionTuning()

	assert.False(t, suspicionMarkAt(0, false, tuning).Shown)
	assert.False(t, suspicionMarkAt(tuning.WaryAt-1, false, tuning).Shown, "nothing below wary")

	wary := suspicionMarkAt(tuning.WaryAt, false, tuning)
	assert.True(t, wary.Shown)
	assert.Equal(t, suspicionWaryColor, wary.Color)
	assert.False(t, wary.Watching)

	half := suspicionMarkAt(500, false, tuning)
	assert.InDelta(t, 0.5, half.Fill, 1e-6)
	assert.Greater(t, half.Fill, wary.Fill)

	assert.Equal(t, float32(1), suspicionMarkAt(world.SuspicionMax*3, false, tuning).Fill, "held at a whole ring")
}

func TestTheMarkOfAnNpcThatWatchesIsBrightAndDrawsALine(t *testing.T) {
	tuning := world.DefaultSuspicionTuning()

	watching := suspicionMarkAt(tuning.WatchAt, true, tuning)
	assert.True(t, watching.Shown)
	assert.True(t, watching.Watching)
	assert.Equal(t, suspicionWatchColor, watching.Color)
	assert.NotEqual(t, suspicionWaryColor, watching.Color)

	// A watcher whose level has fallen between CalmAt and WaryAt (a low calm) still shows
	assert.True(t, suspicionMarkAt(tuning.WaryAt-50, true, tuning).Shown)
}

func TestAnArcIsAFractionOfARingFromTheTopClockwise(t *testing.T) {
	center := math.Vector{X: 10, Y: 10}

	assert.Empty(t, arcPoints(center, 5, 0, 20))

	quarter := arcPoints(center, 5, 0.25, 20)
	assert.Len(t, quarter, 6, "a quarter of 20 segments is 5 lines")
	assert.InDelta(t, 10, quarter[0].X, 1e-4)
	assert.InDelta(t, 5, quarter[0].Y, 1e-4, "it starts at the top")
	assert.InDelta(t, 15, quarter[len(quarter)-1].X, 1e-3, "and a quarter turn is at the right")
	assert.InDelta(t, 10, quarter[len(quarter)-1].Y, 1e-3)

	whole := arcPoints(center, 5, 1, 20)
	assert.Len(t, whole, 21)
	assert.InDelta(t, whole[0].X, whole[len(whole)-1].X, 1e-3, "a whole ring closes")
	assert.InDelta(t, whole[0].Y, whole[len(whole)-1].Y, 1e-3)
}
