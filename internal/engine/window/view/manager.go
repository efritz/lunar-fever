package view

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

type Manager struct {
	initialized bool
	views       []View
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) NumViews() int {
	return len(m.views)
}

func (m *Manager) Add(view View) {
	if m.initialized {
		view.Init()
	}

	m.views = append(m.views, view)
}

// Remove takes the view out of the manager and exits it.
func (m *Manager) Remove(view View) {
	var removed []View
	filtered := m.views[:0]
	for _, v := range m.views {
		if areViewsEqual(v, view) {
			removed = append(removed, v)
		} else {
			filtered = append(filtered, v)
		}
	}

	m.views = filtered

	for _, v := range removed {
		v.Exit()
	}
}

// closer is a view that leaves by itself once it is asked to, such as a TransitionView
// that fades out first.
type closer interface {
	Close()
}

// Clear empties the manager. A view that can close itself is asked to, and stays until it
// has; every other view is removed and exited at once.
func (m *Manager) Clear() {
	var removed []View
	remaining := m.views[:0]
	for _, v := range m.views {
		if c, ok := v.(closer); ok {
			c.Close()
			remaining = append(remaining, v)
		} else {
			removed = append(removed, v)
		}
	}

	m.views = remaining

	for _, v := range removed {
		v.Exit()
	}
}

func (m *Manager) Init() {
	for _, v := range m.views {
		v.Init()
	}

	m.initialized = true
}

func (m *Manager) Exit() {
	for _, v := range m.views {
		v.Exit()
	}

	m.views = m.views[:0]
}

func (m *Manager) Update(elapsedMs int64) {
	hasFocus := true

	// Create a copy of the view list to iterate. This allows a view to be removed during
	// a view's update method without concurrent modification issues.
	viewCopy := make([]View, len(m.views))
	copy(viewCopy, m.views)

	// Iterate the registered views in reverse order so that the top most (visible) view is
	// updated first.

	for i := len(viewCopy) - 1; i >= 0; i-- {
		v := viewCopy[i]

		// Do not process this view if it has been removed by another view's update method
		// during this tick.
		if !slices.Contains(m.views, v) {
			continue
		}

		span := telemetry.StartFor(v)
		v.Update(elapsedMs, hasFocus)
		span.End()

		// If this view is not an overlay, or if we've already encountered a non-overlay view,
		// set hasFocus to false for the next view.
		hasFocus = hasFocus && v.IsOverlay()
	}
}

func (m *Manager) Render(elapsedMs int64) {
	for _, v := range m.views {
		span := telemetry.StartFor(v)
		v.Render(elapsedMs)
		span.End()
	}
}
