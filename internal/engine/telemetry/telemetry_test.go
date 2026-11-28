package telemetry

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeSystem struct{}

func find(t *testing.T, snapshot Snapshot, path string) SpanStats {
	t.Helper()

	for _, span := range snapshot.Spans {
		if span.Path == path {
			return span
		}
	}

	require.Failf(t, "no such span", "%s in %+v", path, snapshot.Spans)
	return SpanStats{}
}

func TestDisabledSpansRecordNothing(t *testing.T) {
	Disable()
	Reset()

	span := Start("frame")
	span.End()
	StartFor(fakeSystem{}).End()

	assert.Empty(t, Take().Spans)
}

func TestSpansNest(t *testing.T) {
	Enable()
	defer Disable()

	for i := 0; i < 3; i++ {
		frame := Start("frame")
		update := Start("update")
		time.Sleep(2 * time.Millisecond)
		update.End()
		render := StartFor(&fakeSystem{})
		render.End()
		frame.End()
	}

	snapshot := Take()
	frame := find(t, snapshot, "frame")
	update := find(t, snapshot, "frame/update")
	system := find(t, snapshot, "frame/engine/telemetry.fakeSystem")

	assert.Equal(t, int64(3), frame.Calls)
	assert.Equal(t, int64(3), update.Calls)
	assert.Equal(t, int64(3), system.Calls)
	assert.GreaterOrEqual(t, update.TotalMs, 6.0)

	// A parent's self time leaves out its children's
	assert.InDelta(t, frame.TotalMs-update.TotalMs-system.TotalMs, frame.SelfMs, 0.001)
	assert.Equal(t, 0, frame.Depth)
	assert.Equal(t, 1, update.Depth)
}

func TestSpansListedCostliestFirst(t *testing.T) {
	Enable()
	defer Disable()

	frame := Start("frame")
	cheap := Start("cheap")
	cheap.End()
	costly := Start("costly")
	time.Sleep(2 * time.Millisecond)
	costly.End()
	frame.End()

	snapshot := Take()
	require.Len(t, snapshot.Spans, 3)
	assert.Equal(t, "frame/costly", snapshot.Spans[1].Path)
	assert.Equal(t, "frame/cheap", snapshot.Spans[2].Path)
}

func TestFrameRates(t *testing.T) {
	Enable()
	defer Disable()

	for i := 0; i < 5; i++ {
		frame := Start("frame")
		update := Start("update")
		update.End()
		frame.End()
	}

	snapshot := Take()
	assert.Greater(t, snapshot.FramesPerSec, 0.0)
	assert.Equal(t, snapshot.FramesPerSec, snapshot.UpdatesPerSec)
	assert.Zero(t, snapshot.RendersPerSec)
}

func TestResetKeepsSpansButClearsCounts(t *testing.T) {
	Enable()
	defer Disable()

	Start("frame").End()
	Reset()
	assert.Empty(t, Take().Spans)

	Start("frame").End()
	assert.Equal(t, int64(1), find(t, Take(), "frame").Calls)
}

func TestPercentilesOnlyCoverRecentCalls(t *testing.T) {
	Enable()
	defer Disable()

	// One slow call, followed by enough fast ones to push it out of the samples
	slow := Start("work")
	time.Sleep(5 * time.Millisecond)
	slow.End()
	for i := 0; i < sampleCount; i++ {
		Start("work").End()
	}

	work := find(t, Take(), "work")
	assert.Equal(t, int64(sampleCount+1), work.Calls)
	assert.GreaterOrEqual(t, work.MaxMs, 5.0)
	assert.Less(t, work.P99Ms, 1.0)
}

func BenchmarkSpanDisabled(b *testing.B) {
	Disable()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		Start("work").End()
	}
}

func BenchmarkSpanEnabled(b *testing.B) {
	Enable()
	defer Disable()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		StartFor(&fakeSystem{}).End()
	}
}
