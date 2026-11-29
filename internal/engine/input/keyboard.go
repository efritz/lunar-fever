package input

import (
	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/go-gl/glfw/v3.2/glfw"
	"maps"
)

type KeyboardState struct {
	curr KeySet
	prev KeySet
	next KeySet
}

type KeySet datastructures.Set[glfw.Key]

func NewKeyboardState() *KeyboardState {
	return &KeyboardState{
		curr: KeySet{},
		prev: KeySet{},
		next: KeySet{},
	}
}

func (s *KeyboardState) OnKeyChange(key glfw.Key, action glfw.Action) {
	switch action {
	case glfw.Press:
		s.next[key] = struct{}{}

	case glfw.Release:
		delete(s.next, key)
	}
}

func (s *KeyboardState) Update() {
	s.curr, s.prev, s.next = s.next, s.curr, s.prev
	clear(s.next)
	maps.Copy(s.next, s.curr)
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
