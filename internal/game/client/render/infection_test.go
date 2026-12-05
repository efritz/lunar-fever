package render

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInfectionBeamBrightensAndClosesInAsTheInfectionFills(t *testing.T) {
	start, middle, end := beamAt(0), beamAt(0.5), beamAt(1)

	assert.Less(t, start.Color.A, middle.Color.A)
	assert.Less(t, middle.Color.A, end.Color.A)
	assert.Equal(t, float32(1), end.Color.A)
	assert.Less(t, start.Thickness, end.Thickness)
	assert.Greater(t, start.PulseRadius, end.PulseRadius)
	assert.Equal(t, infectionPulseNear, end.PulseRadius)
}

func TestInfectionBeamHoldsProgressBetweenZeroAndOne(t *testing.T) {
	assert.Equal(t, beamAt(0), beamAt(-3))
	assert.Equal(t, beamAt(1), beamAt(7))
}
