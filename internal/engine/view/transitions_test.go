package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestTransitionView(overlay bool) (*TransitionView, *fakeView, *Manager) {
	m := NewManager()
	inner := newFakeView("inner", overlay, nil)
	tv := NewTransitionView(inner, m).(*TransitionView)
	m.Add(tv)
	return tv, inner, m
}

func TestNewTransitionView(t *testing.T) {
	tv, inner, _ := newTestTransitionView(false)
	assert.Same(t, inner, tv.InnerView())
	assert.Equal(t, ViewStateTransitionOn, tv.state)
	assert.Equal(t, int64(500), tv.transitionOnTime)
	assert.Equal(t, int64(500), tv.transitionOffTime)
	assert.False(t, tv.isExiting)
}

func TestTransitionViewDelegates(t *testing.T) {
	for _, overlay := range []bool{false, true} {
		tv, inner, _ := newTestTransitionView(overlay)
		tv.Init()
		tv.Render(7)
		tv.Exit()

		assert.Equal(t, 1, inner.inits)
		assert.Equal(t, 1, inner.renders)
		assert.Equal(t, 1, inner.exits)
		assert.Equal(t, overlay, tv.IsOverlay())
	}
}

func TestTransitionViewTransitionOn(t *testing.T) {
	tv, inner, _ := newTestTransitionView(false)

	tv.Update(100, true)
	assert.Equal(t, ViewStateTransitionOn, tv.state)
	assert.InDelta(t, 0.2, tv.transitionPosition, 1e-9)
	assert.Equal(t, 1, inner.updates, "inner view is updated while transitioning on")

	tv.Update(300, true)
	assert.Equal(t, ViewStateTransitionOn, tv.state)
	assert.InDelta(t, 0.8, tv.transitionPosition, 1e-9)

	tv.Update(300, true)
	assert.Equal(t, ViewStateActive, tv.state)
	assert.InDelta(t, 1, tv.transitionPosition, 1e-9)

	tv.Update(16, true)
	assert.Equal(t, ViewStateActive, tv.state)
	assert.Equal(t, 4, inner.updates)
	assert.True(t, inner.lastFocus)
}

func TestTransitionViewLosingFocus(t *testing.T) {
	tv, inner, m := newTestTransitionView(false)
	tv.Update(500, true)
	require.Equal(t, ViewStateActive, tv.state)

	tv.Update(250, false)
	assert.Equal(t, ViewStateTransitionOff, tv.state)
	assert.InDelta(t, 0.5, tv.transitionPosition, 1e-9)

	tv.Update(250, false)
	assert.Equal(t, ViewStateHidden, tv.state)
	assert.InDelta(t, 0, tv.transitionPosition, 1e-9)

	assert.Equal(t, 1, inner.updates, "inner view is not updated without focus")
	assert.Equal(t, 1, m.NumViews(), "a hidden view stays registered")
	assert.Zero(t, inner.exits)

	// Regaining focus transitions back on.
	tv.Update(100, true)
	assert.Equal(t, ViewStateTransitionOn, tv.state)
	assert.Equal(t, 2, inner.updates)
}

func TestTransitionViewExiting(t *testing.T) {
	tv, inner, m := newTestTransitionView(false)
	tv.Update(500, true)
	require.Equal(t, ViewStateActive, tv.state)

	tv.BeginExiting()
	tv.Update(200, true)
	assert.Equal(t, ViewStateTransitionOff, tv.state)
	assert.InDelta(t, 0.6, tv.transitionPosition, 1e-9)
	assert.Equal(t, 1, m.NumViews())
	assert.Zero(t, inner.exits)
	assert.Equal(t, 1, inner.updates, "inner view is not updated while exiting")

	tv.Update(400, true)
	assert.Equal(t, 0, m.NumViews(), "view removes itself once fully transitioned off")
	assert.Equal(t, 1, inner.exits)
}

func TestTransitionViewZeroTransitionTimes(t *testing.T) {
	tv, inner, m := newTestTransitionView(false)
	tv.transitionOnTime = 0
	tv.transitionOffTime = 0

	tv.Update(1, true)
	assert.Equal(t, ViewStateActive, tv.state)
	assert.InDelta(t, 1, tv.transitionPosition, 1e-9)

	tv.Update(1, false)
	assert.Equal(t, ViewStateHidden, tv.state)

	tv.BeginExiting()
	tv.Update(1, true)
	assert.Equal(t, 0, m.NumViews())
	assert.Equal(t, 1, inner.exits)
}

func TestTransitionViewZeroElapsedDoesNotFinish(t *testing.T) {
	tv, inner, m := newTestTransitionView(false)

	// The first tick of the game passes no elapsed time; a fresh view is still
	// transitioning on.
	tv.Update(0, true)
	assert.Equal(t, ViewStateTransitionOn, tv.state)
	assert.InDelta(t, 0, tv.transitionPosition, 1e-9)

	tv.Update(500, true)
	require.Equal(t, ViewStateActive, tv.state)

	// An active view that begins exiting is not removed by a tick with no elapsed time.
	tv.BeginExiting()
	tv.Update(0, true)
	assert.Equal(t, ViewStateTransitionOff, tv.state)
	assert.Equal(t, 1, m.NumViews())
	assert.Zero(t, inner.exits)
}

func TestTransitionViewThroughManager(t *testing.T) {
	m := NewManager()
	bottom := newFakeView("bottom", false, nil)
	m.Add(bottom)
	inner := newFakeView("inner", false, nil)
	tv := NewTransitionView(inner, m)
	m.Add(tv)
	m.Init()
	assert.Equal(t, 1, inner.inits)

	m.Update(500)
	assert.Equal(t, 1, inner.updates)
	assert.False(t, bottom.lastFocus)

	m.Clear()
	assert.Equal(t, 1, m.NumViews(), "plain views are cleared, transition views exit")

	m.Update(500)
	assert.Zero(t, m.NumViews())
	assert.Equal(t, 1, inner.exits)
}
