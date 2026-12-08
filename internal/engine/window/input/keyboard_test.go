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

// What is typed is read on the update after it, in order, and once.
func TestKeyboardStateTyped(t *testing.T) {
	state := NewKeyboardState()
	assert.Empty(t, state.Typed())

	state.OnChar('h')
	state.OnChar('i')
	assert.Empty(t, state.Typed(), "nothing is seen before an update")

	state.Update()
	assert.Equal(t, []rune("hi"), state.Typed())

	state.OnChar('!')
	state.Update()
	assert.Equal(t, []rune("!"), state.Typed())

	state.Update()
	assert.Empty(t, state.Typed())
}

// A held key is struck when it is pressed and each time the system repeats it, and is
// newly down only the once.
func TestKeyboardStateStruck(t *testing.T) {
	state := NewKeyboardState()

	state.OnKeyChange(glfw.KeyBackspace, glfw.Press)
	state.Update()
	assert.True(t, state.IsKeyStruck(glfw.KeyBackspace))
	assert.True(t, state.IsKeyNewlyDown(glfw.KeyBackspace))

	state.Update()
	assert.False(t, state.IsKeyStruck(glfw.KeyBackspace), "held, and not repeated yet")
	assert.True(t, state.IsKeyDown(glfw.KeyBackspace))

	state.OnKeyChange(glfw.KeyBackspace, glfw.Repeat)
	state.Update()
	assert.True(t, state.IsKeyStruck(glfw.KeyBackspace))
	assert.False(t, state.IsKeyNewlyDown(glfw.KeyBackspace))

	// A key pressed and released between two updates was still struck.
	state.OnKeyChange(glfw.KeyBackspace, glfw.Release)
	state.Update()
	state.OnKeyChange(glfw.KeyBackspace, glfw.Press)
	state.OnKeyChange(glfw.KeyBackspace, glfw.Release)
	state.Update()
	assert.True(t, state.IsKeyStruck(glfw.KeyBackspace))
	assert.False(t, state.IsKeyDown(glfw.KeyBackspace))
}

func TestKeyboardCapture(t *testing.T) {
	k := NewKeyboardState()
	k.OnKeyChange(glfw.KeyW, glfw.Press)
	k.OnChar('w')
	k.Update()
	assert.True(t, k.IsKeyDown(glfw.KeyW))

	// Taken mid-update, the keyboard is silent at once and the other has what it said.
	k.Capture()
	assert.False(t, k.IsKeyDown(glfw.KeyW))
	assert.Empty(t, k.Typed())
	assert.True(t, k.Captured().IsKeyNewlyDown(glfw.KeyW))
	assert.Equal(t, []rune{'w'}, k.Captured().Typed())

	// A key that arrives while it is taken goes to the other only.
	k.OnKeyChange(glfw.KeyA, glfw.Press)
	k.OnChar('a')
	k.Update()
	assert.False(t, k.IsKeyDown(glfw.KeyA))
	assert.False(t, k.IsKeyStruck(glfw.KeyA))
	assert.Empty(t, k.Typed())
	assert.True(t, k.Captured().IsKeyNewlyDown(glfw.KeyA))
	assert.True(t, k.Captured().IsKeyDown(glfw.KeyW))
	assert.Equal(t, []rune{'a'}, k.Captured().Typed())

	// A key held on is newly down once, as on the keyboard itself
	k.Update()
	assert.True(t, k.Captured().IsKeyDown(glfw.KeyA))
	assert.False(t, k.Captured().IsKeyNewlyDown(glfw.KeyA))

	// Released, it stays silent for the rest of the update, and then what is still held is
	// down again.
	k.Release()
	assert.False(t, k.IsKeyDown(glfw.KeyA))
	k.Update()
	assert.True(t, k.IsKeyDown(glfw.KeyA))
	assert.True(t, k.IsKeyDown(glfw.KeyW))
	k.OnKeyChange(glfw.KeyW, glfw.Release)
	k.Update()
	assert.False(t, k.IsKeyDown(glfw.KeyW))
}

// A key that ends a capture is still held for some updates after (a press lasts longer than
// one), and is not pressed again by the keyboard that resumes: if it were, the key that closes
// the console would open the pause menu, and the backtick that closes it would open it again.
func TestKeyboardCaptureEndedByAKeyThatIsStillHeld(t *testing.T) {
	k := NewKeyboardState()
	k.Capture()

	k.OnKeyChange(glfw.KeyEscape, glfw.Press)
	k.Update()
	assert.True(t, k.Captured().IsKeyNewlyDown(glfw.KeyEscape))

	// The key is seen by the capture, which ends, and it goes on being held
	k.Release()
	k.Update()
	assert.True(t, k.IsKeyDown(glfw.KeyEscape), "what is held is down again")
	assert.False(t, k.IsKeyNewlyDown(glfw.KeyEscape), "and was not pressed again")

	k.Update()
	assert.True(t, k.IsKeyDown(glfw.KeyEscape))
	assert.False(t, k.IsKeyNewlyDown(glfw.KeyEscape))

	// A key pressed after the capture ended is pressed
	k.OnKeyChange(glfw.KeyEscape, glfw.Release)
	k.Update()
	k.OnKeyChange(glfw.KeyEscape, glfw.Press)
	k.Update()
	assert.True(t, k.IsKeyNewlyDown(glfw.KeyEscape))
}
