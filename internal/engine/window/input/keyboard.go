package input

import (
	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/go-gl/glfw/v3.3/glfw"
	"maps"
)

type KeyboardState struct {
	curr KeySet
	prev KeySet
	next KeySet

	// struck holds the keys pressed, or repeated by the system while held, between the last
	// two updates, and typed the characters those keys made, in the order they were typed.
	// The next of each collects what arrives before the next update.
	struck     KeySet
	nextStruck KeySet
	typed      []rune
	nextTyped  []rune

	// capturing is true from Capture until the Update after Release, and over that time
	// everything the keyboard has to say is said by taken instead: this keyboard reports
	// no key down and no character typed. releasing is Release having been called.
	capturing bool
	releasing bool
	taken     *KeyboardState
}

type KeySet datastructures.Set[glfw.Key]

func NewKeyboardState() *KeyboardState {
	return &KeyboardState{
		curr:       KeySet{},
		prev:       KeySet{},
		next:       KeySet{},
		struck:     KeySet{},
		nextStruck: KeySet{},
	}
}

func (s *KeyboardState) OnKeyChange(key glfw.Key, action glfw.Action) {
	switch action {
	case glfw.Press:
		s.next[key] = struct{}{}
		s.nextStruck[key] = struct{}{}

	case glfw.Repeat:
		s.nextStruck[key] = struct{}{}

	case glfw.Release:
		delete(s.next, key)
	}
}

// OnChar takes a character the keyboard typed: what the keys held stand for in the
// player's layout, with shift and the rest applied. A key that types nothing, such as
// enter or backspace, makes none.
func (s *KeyboardState) OnChar(char rune) {
	s.nextTyped = append(s.nextTyped, char)
}

func (s *KeyboardState) Update() {
	s.curr, s.prev, s.next = s.next, s.curr, s.prev
	clear(s.next)
	maps.Copy(s.next, s.curr)

	s.struck, s.nextStruck = s.nextStruck, s.struck
	clear(s.nextStruck)
	s.typed, s.nextTyped = s.nextTyped, s.typed[:0]

	if s.releasing {
		s.capturing, s.releasing = false, false

		// This keyboard said nothing while it was taken, so its previous state is empty and a
		// key still held (a press lasts longer than an update) would be pressed again: what
		// closed the console would be read by the game. What was held is what the capture last
		// saw.
		clear(s.prev)
		maps.Copy(s.prev, s.taken.curr)
	}
	if s.capturing {
		s.take()
	}
}

// Capture takes the keyboard for something that reads text, such as a console: from now,
// including the rest of this update, the keyboard reports nothing, and Captured reports what
// it would have. The keys are still followed, so that what is held when the capture ends is
// down again.
func (s *KeyboardState) Capture() {
	if s.taken == nil {
		s.taken = NewKeyboardState()
	}

	s.capturing, s.releasing = true, false
	s.take()
}

// Release ends a capture. The keyboard says nothing until the next update, so that the key
// that ended it is not also pressed for whatever reads the keyboard after.
func (s *KeyboardState) Release() {
	if s.capturing {
		s.releasing = true
	}
}

// Captured returns the keyboard as it would be reported without the capture. It is the
// same keyboard each time, updated whenever this one is.
func (s *KeyboardState) Captured() *KeyboardState {
	return s.taken
}

// take moves what the keyboard reports to the captured keyboard, and leaves this one
// reporting nothing.
func (s *KeyboardState) take() {
	// What the captured keyboard last had is what it had before, so that a key held across
	// updates is newly down in the first and not in the rest. This keyboard's own previous
	// state is empty, as it reported nothing.
	t := s.taken
	t.curr, t.prev = t.prev, t.curr
	clear(t.curr)
	maps.Copy(t.curr, s.curr)
	clear(t.struck)
	maps.Copy(t.struck, s.struck)

	clear(s.curr)
	clear(s.prev)
	clear(s.struck)

	t.typed = append(t.typed[:0], s.typed...)
	s.typed = s.typed[:0]
}

func (s *KeyboardState) IsKeyDown(key glfw.Key) bool {
	_, ok := s.curr[key]
	return ok
}

func (s *KeyboardState) WasKeyDown(key glfw.Key) bool {
	_, ok := s.prev[key]
	return ok
}

func (s *KeyboardState) IsKeyNewlyDown(key glfw.Key) bool {
	return s.IsKeyDown(key) && !s.WasKeyDown(key)
}

// IsKeyStruck reports whether the key was pressed since the last update, or repeated by
// the system because it is held. It is for a key that edits text, which goes on doing so
// while it is held. A control of the game asks IsKeyNewlyDown, which a held key answers
// once.
func (s *KeyboardState) IsKeyStruck(key glfw.Key) bool {
	_, ok := s.struck[key]
	return ok
}

// Typed returns the characters typed since the last update, in order. The slice is the
// keyboard's, and holds something else after the next update.
func (s *KeyboardState) Typed() []rune {
	return s.typed
}

// Axis reads a pair of keys as a direction along an axis: -1 while only the first is held,
// +1 while only the second is, and 0 while neither or both are.
func (s *KeyboardState) Axis(negative, positive glfw.Key) int {
	axis := 0
	if s.IsKeyDown(negative) {
		axis--
	}
	if s.IsKeyDown(positive) {
		axis++
	}

	return axis
}
