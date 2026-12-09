package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

func TestClockCountsWhatTheUpdatesAreTold(t *testing.T) {
	w := &World{}
	s := NewClockSystem(w)
	assert.Equal(t, int64(0), w.Clock())

	for range 10 {
		s.Process(constants.StepMs)
	}
	assert.Equal(t, 10*int64(constants.StepMs), w.Clock())

	// An update that is handed less time, as the radial menu hands one, counts less
	s.Process(constants.StepMs / 4)
	assert.Equal(t, 10*int64(constants.StepMs)+int64(constants.StepMs/4), w.Clock())
}

func TestTwoWorldsSteppedTheSameAgreeOnTheClock(t *testing.T) {
	a, b := &World{}, &World{}
	sa, sb := NewClockSystem(a), NewClockSystem(b)

	for range 100 {
		sa.Process(constants.StepMs)
		sb.Process(constants.StepMs)
	}

	assert.Equal(t, a.Clock(), b.Clock())
}

func TestSetClockMovesItAndRefusesTheTimeBeforeTheStart(t *testing.T) {
	w := &World{}
	assert.True(t, w.SetClock(5000))
	assert.Equal(t, int64(5000), w.Clock())

	NewClockSystem(w).Process(constants.StepMs)
	assert.Equal(t, 5000+int64(constants.StepMs), w.Clock())

	assert.False(t, w.SetClock(-1))
	assert.Equal(t, 5000+int64(constants.StepMs), w.Clock())
}
