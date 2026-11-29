package input

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

type keyEvent struct {
	key    glfw.Key
	action glfw.Action
}

func TestKeyboardState(t *testing.T) {
	type expectation struct {
		down, was, newly bool
	}

	testCases := []struct {
		name   string
		frames [][]keyEvent // events delivered before each Update
		want   []expectation
	}{
		{
			name:   "never pressed",
			frames: [][]keyEvent{nil, nil},
			want:   []expectation{{}, {}},
		},
		{
			name:   "press and hold",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Press}}, nil, nil},
			want:   []expectation{{down: true, newly: true}, {down: true, was: true}, {down: true, was: true}},
		},
		{
			name:   "press then release",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Press}}, {{glfw.KeyA, glfw.Release}}, nil},
			want:   []expectation{{down: true, newly: true}, {was: true}, {}},
		},
		{
			name:   "repeat does not change state",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Press}}, {{glfw.KeyA, glfw.Repeat}}},
			want:   []expectation{{down: true, newly: true}, {down: true, was: true}},
		},
		{
			name:   "repeat alone does not press",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Repeat}}},
			want:   []expectation{{}},
		},
		{
			name:   "press and release within one frame is missed",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Press}, {glfw.KeyA, glfw.Release}}},
			want:   []expectation{{}},
		},
		{
			name:   "release and repress",
			frames: [][]keyEvent{{{glfw.KeyA, glfw.Press}}, {{glfw.KeyA, glfw.Release}}, {{glfw.KeyA, glfw.Press}}},
			want:   []expectation{{down: true, newly: true}, {was: true}, {down: true, newly: true}},
		},
		{
			name:   "other keys do not interfere",
			frames: [][]keyEvent{{{glfw.KeyB, glfw.Press}}, {{glfw.KeyA, glfw.Press}, {glfw.KeyB, glfw.Release}}},
			want:   []expectation{{}, {down: true, newly: true}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewKeyboardState()
			for i, events := range tc.frames {
				for _, e := range events {
					s.OnKeyChange(e.key, e.action)
				}

				// Events are not visible until the next update.
				if len(events) > 0 {
					assert.Equal(t, i > 0 && tc.want[i-1].down, s.IsKeyDown(glfw.KeyA), "frame %d before update", i)
				}

				s.Update()
				assert.Equal(t, tc.want[i].down, s.IsKeyDown(glfw.KeyA), "frame %d down", i)
				assert.Equal(t, tc.want[i].was, s.WasKeyDown(glfw.KeyA), "frame %d was", i)
				assert.Equal(t, tc.want[i].newly, s.IsKeyNewlyDown(glfw.KeyA), "frame %d newly", i)
			}
		})
	}
}

func TestKeyboardStateMultipleKeys(t *testing.T) {
	s := NewKeyboardState()
	s.OnKeyChange(glfw.KeyLeftShift, glfw.Press)
	s.Update()
	s.OnKeyChange(glfw.KeyP, glfw.Press)
	s.Update()

	assert.True(t, s.IsKeyDown(glfw.KeyLeftShift))
	assert.False(t, s.IsKeyNewlyDown(glfw.KeyLeftShift))
	assert.True(t, s.IsKeyDown(glfw.KeyP))
	assert.True(t, s.IsKeyNewlyDown(glfw.KeyP))
	assert.False(t, s.IsKeyDown(glfw.KeyQ))
}
