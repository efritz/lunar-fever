package view

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagerAddBeforeInit(t *testing.T) {
	var log []string
	m := NewManager()
	a := newFakeView("a", false, &log)
	b := newFakeView("b", false, &log)

	m.Add(a)
	m.Add(b)
	assert.Equal(t, 2, m.NumViews())
	assert.Empty(t, log, "views must not be initialized before the manager is")

	m.Init()
	assert.Equal(t, []string{"a.init", "b.init"}, log)
}

func TestManagerAddAfterInit(t *testing.T) {
	var log []string
	m := NewManager()
	m.Init()

	a := newFakeView("a", false, &log)
	m.Add(a)
	assert.Equal(t, 1, m.NumViews())
	assert.Equal(t, 1, a.inits)
}

func TestManagerRemove(t *testing.T) {
	testCases := []struct {
		name      string
		remove    []int
		remaining []int
	}{
		{name: "first", remove: []int{0}, remaining: []int{1, 2}},
		{name: "middle", remove: []int{1}, remaining: []int{0, 2}},
		{name: "last", remove: []int{2}, remaining: []int{0, 1}},
		{name: "several", remove: []int{2, 0}, remaining: []int{1}},
		{name: "all", remove: []int{0, 1, 2}, remaining: []int{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewManager()
			views := []*fakeView{newFakeView("a", false, nil), newFakeView("b", false, nil), newFakeView("c", false, nil)}
			for _, v := range views {
				m.Add(v)
			}

			for _, i := range tc.remove {
				m.Remove(views[i])
			}

			require.Equal(t, len(tc.remaining), m.NumViews())
			for i, j := range tc.remaining {
				assert.Same(t, views[j], m.views[i])
			}
			for i, v := range views {
				removed := slices.Contains(tc.remove, i)
				assert.Equal(t, removed, v.exits == 1, "Remove exits the views it removes, and only those")
			}
		})
	}
}

func TestManagerRemoveUnknownView(t *testing.T) {
	m := NewManager()
	a := newFakeView("a", false, nil)
	m.Add(a)

	m.Remove(newFakeView("other", false, nil))
	assert.Equal(t, 1, m.NumViews())
}

func TestManagerRemoveUnwrapsTransitionViews(t *testing.T) {
	m := NewManager()
	inner := newFakeView("inner", false, nil)
	other := newFakeView("other", false, nil)
	wrap := func() View { return NewTransitionView(m, func(*Transition) View { return inner }) }
	m.Add(wrap())
	m.Add(other)

	// Removing by the inner view removes the wrapper.
	m.Remove(inner)
	require.Equal(t, 1, m.NumViews())
	assert.Same(t, other, m.views[0])

	// Removing by a wrapper removes the wrapped view.
	m.Add(inner)
	m.Remove(wrap())
	require.Equal(t, 1, m.NumViews())
	assert.Same(t, other, m.views[0])
}

func TestManagerClear(t *testing.T) {
	m := NewManager()
	plain := newFakeView("plain", false, nil)
	inner := newFakeView("inner", false, nil)
	tv := NewTransitionView(m, func(*Transition) View { return inner }).(*TransitionView)
	m.Add(tv)
	m.Add(plain)

	m.Clear()

	// Plain views are removed and exited at once; transition views begin closing instead.
	require.Equal(t, 1, m.NumViews())
	assert.Same(t, tv, m.views[0])
	assert.True(t, tv.transition.closing)
	assert.Equal(t, 1, plain.exits)
	assert.Zero(t, inner.exits)
}

func TestManagerClearMultiplePlainViews(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(newFakeView("a", false, &log))
	m.Add(newFakeView("b", false, &log))
	m.Add(newFakeView("c", false, &log))

	m.Clear()
	assert.Zero(t, m.NumViews())
	assert.Equal(t, []string{"a.exit", "b.exit", "c.exit"}, log)
}

func TestManagerExit(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(newFakeView("a", false, &log))
	m.Add(newFakeView("b", false, &log))

	m.Exit()
	assert.Equal(t, []string{"a.exit", "b.exit"}, log)
	assert.Zero(t, m.NumViews())
}

func TestManagerRender(t *testing.T) {
	var log []string
	m := NewManager()
	m.Add(newFakeView("a", false, &log))
	m.Add(newFakeView("b", true, &log))

	m.Render(16)
	assert.Equal(t, []string{"a.render 16", "b.render 16"}, log)
}

func TestManagerUpdateFocus(t *testing.T) {
	testCases := []struct {
		name     string
		overlays []bool // bottom to top
		focus    []bool // expected focus per view, bottom to top
	}{
		{name: "single", overlays: []bool{false}, focus: []bool{true}},
		{name: "two screens", overlays: []bool{false, false}, focus: []bool{false, true}},
		{name: "overlay on screen", overlays: []bool{false, true}, focus: []bool{true, true}},
		{name: "two overlays on screen", overlays: []bool{false, true, true}, focus: []bool{true, true, true}},
		{name: "screen under screen under overlay", overlays: []bool{false, false, true}, focus: []bool{false, true, true}},
		{name: "overlay under screen", overlays: []bool{true, false}, focus: []bool{false, true}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var log []string
			m := NewManager()
			views := make([]*fakeView, len(tc.overlays))
			for i, overlay := range tc.overlays {
				views[i] = newFakeView(string(rune('a'+i)), overlay, &log)
				m.Add(views[i])
			}

			m.Update(10)

			for i, v := range views {
				assert.Equal(t, 1, v.updates, "view %d", i)
				assert.Equal(t, int64(10), v.lastUpdate, "view %d", i)
				assert.Equal(t, tc.focus[i], v.lastFocus, "view %d", i)
			}

			// Top-most view is updated first.
			require.Len(t, log, len(views))
			assert.Equal(t, views[len(views)-1].name, log[0][:1])
		})
	}
}

func TestManagerUpdateSkipsViewsRemovedDuringUpdate(t *testing.T) {
	m := NewManager()
	bottom := newFakeView("bottom", false, nil)
	top := newFakeView("top", true, nil)
	top.onUpdate = func() { m.Remove(bottom) }
	m.Add(bottom)
	m.Add(top)

	m.Update(1)
	assert.Equal(t, 1, top.updates)
	assert.Zero(t, bottom.updates)
	assert.Equal(t, 1, m.NumViews())
}

func TestManagerUpdateDoesNotUpdateViewsAddedDuringUpdate(t *testing.T) {
	m := NewManager()
	added := newFakeView("added", false, nil)
	top := newFakeView("top", false, nil)
	top.onUpdate = func() {
		if top.updates == 1 {
			m.Add(added)
		}
	}
	m.Add(top)

	m.Update(1)
	assert.Equal(t, 2, m.NumViews())
	assert.Zero(t, added.updates)

	m.Update(1)
	assert.Equal(t, 1, added.updates)
}
