package input

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type MouseState struct {
	curr FrozenMouseState
	prev FrozenMouseState
	next FrozenMouseState

	// pressedLeft and pressedRight are set by a press of the button and cleared by the
	// update that takes it, so that a press and release between two updates still counts as
	// down for the one update that follows.
	pressedLeft  bool
	pressedRight bool
}

type FrozenMouseState struct {
	X           float64
	Y           float64
	ScrollWheel float64
	LeftButton  bool
	RightButton bool
}

func NewMouseState() *MouseState {
	return &MouseState{}
}

func (s *MouseState) OnPositionChange(xpos, ypos float64) {
	s.next.X = xpos
	s.next.Y = ypos
}

func (s *MouseState) OnScrollChange(yoff float64) {
	s.next.ScrollWheel += yoff
}

func (s *MouseState) OnButtonChange(button glfw.MouseButton, action glfw.Action) {
	switch button {
	case glfw.MouseButtonLeft:
		s.next.LeftButton = action == glfw.Press
		s.pressedLeft = s.pressedLeft || action == glfw.Press

	case glfw.MouseButtonRight:
		s.next.RightButton = action == glfw.Press
		s.pressedRight = s.pressedRight || action == glfw.Press
	}
}

// Update takes what arrived since the last one. A button that was pressed in that time is
// down for this update even if it was let go before it, so that a quick click is never lost
// to a frame that was long enough to hold all of it.
func (s *MouseState) Update() {
	s.curr, s.prev = s.next, s.curr

	s.curr.LeftButton = s.curr.LeftButton || s.pressedLeft
	s.curr.RightButton = s.curr.RightButton || s.pressedRight
	s.pressedLeft, s.pressedRight = false, false
}

// Position returns where the mouse is in the window.
func (s *MouseState) Position() math.Vector {
	return math.Vector{X: float32(s.curr.X), Y: float32(s.curr.Y)}
}

func (s *MouseState) X() float64                 { return s.curr.X }
func (s *MouseState) Y() float64                 { return s.curr.Y }
func (s *MouseState) LeftButton() bool           { return s.curr.LeftButton }
func (s *MouseState) LeftButtonNewlyDown() bool  { return s.curr.LeftButton && !s.prev.LeftButton }
func (s *MouseState) RightButton() bool          { return s.curr.RightButton }
func (s *MouseState) RightButtonNewlyDown() bool { return s.curr.RightButton && !s.prev.RightButton }
func (s *MouseState) ScrollDelta() float64       { return s.curr.ScrollWheel - s.prev.ScrollWheel }
