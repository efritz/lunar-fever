package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestTransitionView adds a transition view around a fake view to a new manager, and
// returns them with the transition the fake view was built with.
func newTestTransitionView(overlay bool) (*TransitionView, *fakeView, *Transition, *Manager) {
	m := NewManager()
	inner := newFakeView("inner", overlay, nil)

	var transition *Transition
	tv := NewTransitionView(m, func(t *Transition) View {
		transition = t
		return inner
	}).(*TransitionView)
	m.Add(tv)

	return tv, inner, transition, m
}

func TestNewTransitionView(t *testing.T) {
	tv, inner, transition, _ := newTestTransitionView(false)
	assert.Same(t, inner, tv.InnerView())
	assert.Zero(t, transition.Alpha(), "a view is invisible when it is added")
}

func TestTransitionViewDelegates(t *testing.T) {
	for _, overlay := range []bool{false, true} {
		tv, inner, _, _ := newTestTransitionView(overlay)
		tv.Init()
		tv.Render(7)
		tv.Exit()

		assert.Equal(t, 1, inner.inits)
		assert.Equal(t, 1, inner.renders)
		assert.Equal(t, 1, inner.exits)
		assert.Equal(t, overlay, tv.IsOverlay())
	}
}

func TestTransitionViewFadesIn(t *testing.T) {
	tv, inner, transition, _ := newTestTransitionView(false)

	tv.Update(transitionMs/5, true)
	assert.InDelta(t, 0.2, transition.Alpha(), 1e-6)

	tv.Update(transitionMs*3/5, true)
	assert.InDelta(t, 0.8, transition.Alpha(), 1e-6)

	tv.Update(transitionMs, true)
	assert.InDelta(t, 1, transition.Alpha(), 1e-6, "alpha stops at fully visible")
	assert.Equal(t, 3, inner.updates, "the view acts on input while it fades in")
}

func TestTransitionViewWithoutFocus(t *testing.T) {
	tv, inner, transition, _ := newTestTransitionView(false)

	tv.Update(transitionMs, false)
	assert.Zero(t, inner.updates, "a view without the focus is not updated")
	assert.InDelta(t, 1, transition.Alpha(), 1e-6, "it still fades in")
}

func TestTransitionViewZeroElapsed(t *testing.T) {
	tv, inner, transition, m := newTestTransitionView(false)

	// The first tick of the game passes no elapsed time.
	tv.Update(0, true)
	assert.Zero(t, transition.Alpha())
	assert.Equal(t, 1, inner.updates)

	tv.Update(transitionMs, true)
	transition.Close()
	tv.Update(0, true)
	assert.Equal(t, 1, m.NumViews(), "a visible view does not leave without time passing")
}

func TestTransitionViewClose(t *testing.T) {
	tv, inner, transition, m := newTestTransitionView(false)
	tv.Update(transitionMs, true)
	require.InDelta(t, 1, transition.Alpha(), 1e-6)
	require.False(t, tv.IsOverlay())

	transition.Close()
	assert.True(t, tv.IsOverlay(), "the views beneath a closing view have the focus")

	tv.Update(transitionMs*2/5, true)
	assert.InDelta(t, 0.6, transition.Alpha(), 1e-6)
	assert.Equal(t, 1, m.NumViews())
	assert.Zero(t, inner.exits)
	assert.Equal(t, 1, inner.updates, "a closing view is not updated")

	tv.Update(transitionMs, true)
	assert.Zero(t, transition.Alpha())
	assert.Zero(t, m.NumViews(), "the view removes itself once it has faded out")
	assert.Equal(t, 1, inner.exits)
}

func TestTransitionViewThroughManager(t *testing.T) {
	m := NewManager()
	bottom := newFakeView("bottom", false, nil)
	m.Add(bottom)
	inner := newFakeView("inner", false, nil)
	m.Add(NewTransitionView(m, func(*Transition) View { return inner }))
	m.Init()
	assert.Equal(t, 1, inner.inits)

	m.Update(transitionMs)
	assert.Equal(t, 1, inner.updates)
	assert.False(t, bottom.lastFocus)

	m.Clear()
	assert.Equal(t, 1, m.NumViews(), "plain views are cleared at once, transition views fade out")
	assert.Equal(t, 1, bottom.exits)

	m.Update(transitionMs)
	assert.Zero(t, m.NumViews())
	assert.Equal(t, 1, inner.exits)
}
