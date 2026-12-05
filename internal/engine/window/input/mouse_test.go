package input

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

func TestMouseStateInitial(t *testing.T) {
	s := NewMouseState()
	s.Update()

	assert.Zero(t, s.X())
	assert.Zero(t, s.Y())
	assert.Zero(t, s.ScrollDelta())
	assert.False(t, s.LeftButton())
	assert.False(t, s.RightButton())
	assert.False(t, s.LeftButtonNewlyDown())
	assert.False(t, s.RightButtonNewlyDown())
}

func TestMouseStatePosition(t *testing.T) {
	s := NewMouseState()
	s.OnPositionChange(10, 20)
	s.OnPositionChange(30, 40)
	assert.Zero(t, s.X(), "not visible until update")

	s.Update()
	assert.Equal(t, 30.0, s.X())
	assert.Equal(t, 40.0, s.Y())

	// Position persists across updates without new events.
	s.Update()
	assert.Equal(t, 30.0, s.X())
	assert.Equal(t, 40.0, s.Y())
}

func TestMouseStateScroll(t *testing.T) {
	testCases := []struct {
		name   string
		frames [][]float64
		deltas []float64
	}{
		{name: "none", frames: [][]float64{nil}, deltas: []float64{0}},
		{name: "single", frames: [][]float64{{1.5}, nil}, deltas: []float64{1.5, 0}},
		{name: "accumulates within a frame", frames: [][]float64{{1, 2, -0.5}}, deltas: []float64{2.5}},
		{name: "across frames", frames: [][]float64{{1}, {-3}, {2}, nil}, deltas: []float64{1, -3, 2, 0}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewMouseState()
			for i, offsets := range tc.frames {
				for _, o := range offsets {
					s.OnScrollChange(o)
				}

				s.Update()
				assert.InDelta(t, tc.deltas[i], s.ScrollDelta(), 1e-9, "frame %d", i)
			}
		})
	}
}

func TestMouseStateButtons(t *testing.T) {
	type event struct {
		button glfw.MouseButton
		action glfw.Action
	}
	type expectation struct {
		left, leftNewly, right, rightNewly bool
	}

	testCases := []struct {
		name   string
		frames [][]event
		want   []expectation
	}{
		{
			name:   "left press and hold",
			frames: [][]event{{{glfw.MouseButtonLeft, glfw.Press}}, nil},
			want:   []expectation{{left: true, leftNewly: true}, {left: true}},
		},
		{
			name:   "right press and release",
			frames: [][]event{{{glfw.MouseButtonRight, glfw.Press}}, {{glfw.MouseButtonRight, glfw.Release}}},
			want:   []expectation{{right: true, rightNewly: true}, {}},
		},
		{
			name:   "both buttons",
			frames: [][]event{{{glfw.MouseButtonLeft, glfw.Press}}, {{glfw.MouseButtonRight, glfw.Press}}},
			want:   []expectation{{left: true, leftNewly: true}, {left: true, right: true, rightNewly: true}},
		},
		{
			name:   "middle button is ignored",
			frames: [][]event{{{glfw.MouseButtonMiddle, glfw.Press}}},
			want:   []expectation{{}},
		},
		{
			name:   "press and release within one frame is down for that frame",
			frames: [][]event{{{glfw.MouseButtonLeft, glfw.Press}, {glfw.MouseButtonLeft, glfw.Release}}, nil},
			want:   []expectation{{left: true, leftNewly: true}, {}},
		},
		{
			name:   "a right click within one frame",
			frames: [][]event{{{glfw.MouseButtonRight, glfw.Press}, {glfw.MouseButtonRight, glfw.Release}}, nil},
			want:   []expectation{{right: true, rightNewly: true}, {}},
		},
		{
			name: "repress after release",
			frames: [][]event{
				{{glfw.MouseButtonLeft, glfw.Press}},
				{{glfw.MouseButtonLeft, glfw.Release}},
				{{glfw.MouseButtonLeft, glfw.Press}},
			},
			want: []expectation{{left: true, leftNewly: true}, {}, {left: true, leftNewly: true}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewMouseState()
			for i, events := range tc.frames {
				for _, e := range events {
					s.OnButtonChange(e.button, e.action)
				}

				s.Update()
				assert.Equal(t, tc.want[i].left, s.LeftButton(), "frame %d left", i)
				assert.Equal(t, tc.want[i].leftNewly, s.LeftButtonNewlyDown(), "frame %d left newly", i)
				assert.Equal(t, tc.want[i].right, s.RightButton(), "frame %d right", i)
				assert.Equal(t, tc.want[i].rightNewly, s.RightButtonNewlyDown(), "frame %d right newly", i)
			}
		})
	}
}
