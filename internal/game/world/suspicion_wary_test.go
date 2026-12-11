package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnNpcBecomesWaryOnceUntilItHasCalmedToNothing(t *testing.T) {
	s := newSuspicionScene(t)
	tuning := s.ctx.Tuning.Suspicion

	var wary []NpcWaryEvent
	s.ctx.NpcWary.Subscribe(func(e NpcWaryEvent) { wary = append(wary, e) })

	// Running raises it past WaryAt: wary once, for running
	s.move(0.4)
	s.run(tuning.WaryAt*1000/tuning.RunningPerSecond+constants.StepMs, constants.StepMs)
	require.Len(t, wary, 1)
	assert.Equal(t, NpcWaryEvent{Observer: s.observer, Subject: s.player, Cause: CauseRunning}, wary[0])

	// It falls below WaryAt and rises again before it is calm: not again
	s.move(0)
	s.run(1000, constants.StepMs)
	s.move(0.4)
	s.run(1000, constants.StepMs)
	assert.Len(t, wary, 1)

	// It falls to nothing, and is roused again: wary again
	s.move(0)
	s.run(20_000, constants.StepMs)
	require.Zero(t, s.level())
	s.move(0.4)
	s.run(tuning.WaryAt*1000/tuning.RunningPerSecond+constants.StepMs, constants.StepMs)
	assert.Len(t, wary, 2)
}

func TestAnNpcMadeWaryByTheConsoleIsWaryForNothingItSaw(t *testing.T) {
	s := newSuspicionScene(t)

	var wary []NpcWaryEvent
	s.ctx.NpcWary.Subscribe(func(e NpcWaryEvent) { wary = append(wary, e) })

	require.True(t, SetSuspicion(s.ctx, s.observer, 300))
	s.run(constants.StepMs, constants.StepMs)

	require.Len(t, wary, 1)
	assert.Equal(t, CauseNone, wary[0].Cause)
}
