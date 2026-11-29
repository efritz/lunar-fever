package camera

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

func TestControllerPansAndZooms(t *testing.T) {
	keyboard, mouse := input.NewKeyboardState(), input.NewMouseState()
	c := NewCamera(displayWidth, displayHeight)
	controller := NewController(c, keyboard, mouse)

	x1, y1, x2 := c.Bounds().Min.X, c.Bounds().Min.Y, c.Bounds().Max.X
	controller.Update(8)
	x, y := c.Bounds().Min.X, c.Bounds().Min.Y
	assert.Equal(t, [2]float32{x1, y1}, [2]float32{x, y}, "nothing held")

	// The camera moves a unit per millisecond, and the view moves the other way
	keyboard.OnKeyChange(glfw.KeyRight, glfw.Press)
	keyboard.Update()
	controller.Update(8)
	x, y = c.Bounds().Min.X, c.Bounds().Min.Y
	assert.InDelta(t, x1+8, x, delta)
	assert.InDelta(t, y1, y, delta)

	keyboard.OnKeyChange(glfw.KeyRight, glfw.Release)
	keyboard.OnKeyChange(glfw.KeyUp, glfw.Press)
	keyboard.Update()
	controller.Update(8)
	y = c.Bounds().Min.Y
	assert.InDelta(t, y1-8, y, delta)

	// Scrolling away zooms out, which widens the view
	keyboard.OnKeyChange(glfw.KeyUp, glfw.Release)
	keyboard.Update()
	mouse.OnScrollChange(-100)
	mouse.Update()
	controller.Update(8)
	xa, xb := c.Bounds().Min.X, c.Bounds().Max.X
	assert.Greater(t, xb-xa, x2-x1)
}
