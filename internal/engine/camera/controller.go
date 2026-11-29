package camera

import (
	"github.com/efritz/lunar-fever/internal/engine/input"
	"github.com/go-gl/glfw/v3.2/glfw"
)

// zoomPerScroll is how much of a zoom level one unit of the scroll wheel is.
const zoomPerScroll = float32(1) / 500

// Controller moves a camera by hand: the arrow keys pan it and the scroll wheel zooms it.
// Whatever shows a map the user looks around (the game, the editor) updates one.
type Controller struct {
	Camera   *Camera
	Keyboard *input.KeyboardState
	Mouse    *input.MouseState
}

func NewController(camera *Camera, keyboard *input.KeyboardState, mouse *input.MouseState) *Controller {
	return &Controller{Camera: camera, Keyboard: keyboard, Mouse: mouse}
}

// Update pans by a unit per millisecond for each arrow key held, and zooms by what the
// scroll wheel has turned since the last update.
func (c *Controller) Update(elapsedMs int64) {
	xDir := int64(0)
	yDir := int64(0)
	if c.Keyboard.IsKeyDown(glfw.KeyUp) {
		yDir++
	}
	if c.Keyboard.IsKeyDown(glfw.KeyDown) {
		yDir--
	}
	if c.Keyboard.IsKeyDown(glfw.KeyLeft) {
		xDir++
	}
	if c.Keyboard.IsKeyDown(glfw.KeyRight) {
		xDir--
	}

	c.Camera.Translate(float32(xDir*elapsedMs), float32(yDir*elapsedMs))
	c.Camera.Zoom(float32(c.Mouse.ScrollDelta()) * zoomPerScroll)
}
