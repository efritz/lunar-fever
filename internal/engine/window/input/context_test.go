package input

import (
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
)

// The callback adapters drop the window and modifier arguments; they never touch the
// window, so a nil one is fine here.

func TestToGlfwKeyCallback(t *testing.T) {
	var gotKey glfw.Key
	var gotAction glfw.Action
	cb := toGlfwKeyCallback(func(key glfw.Key, action glfw.Action) { gotKey, gotAction = key, action })

	cb(nil, glfw.KeyW, 17, glfw.Release, glfw.ModShift)
	assert.Equal(t, glfw.KeyW, gotKey)
	assert.Equal(t, glfw.Release, gotAction)
}

func TestToGlfwCharCallback(t *testing.T) {
	var got []rune
	cb := toGlfwCharCallback(func(char rune) { got = append(got, char) })

	cb(nil, 'h')
	cb(nil, 'é')
	assert.Equal(t, []rune("hé"), got)
}

func TestToGlfwCursorPositionCallback(t *testing.T) {
	var gotX, gotY float64
	cb := toGlfwCursorPositionCallback(func(x, y float64) { gotX, gotY = x, y })

	cb(nil, 12.5, -3)
	assert.Equal(t, 12.5, gotX)
	assert.Equal(t, -3.0, gotY)
}

func TestToGlfwScrollCallback(t *testing.T) {
	var got float64
	cb := toGlfwScrollCallback(func(yoff float64) { got = yoff })

	cb(nil, 99, -2)
	assert.Equal(t, -2.0, got, "only the vertical offset is forwarded")
}

func TestToGlfwMouseButtonCallback(t *testing.T) {
	var gotButton glfw.MouseButton
	var gotAction glfw.Action
	cb := toGlfwMouseButtonCallback(func(button glfw.MouseButton, action glfw.Action) { gotButton, gotAction = button, action })

	cb(nil, glfw.MouseButtonRight, glfw.Press, glfw.ModControl)
	assert.Equal(t, glfw.MouseButtonRight, gotButton)
	assert.Equal(t, glfw.Press, gotAction)
}

func TestCallbacksDriveState(t *testing.T) {
	keyboard := NewKeyboardState()
	mouse := NewMouseState()

	toGlfwKeyCallback(keyboard.OnKeyChange)(nil, glfw.KeySpace, 0, glfw.Press, 0)
	toGlfwCursorPositionCallback(mouse.OnPositionChange)(nil, 5, 6)
	toGlfwScrollCallback(mouse.OnScrollChange)(nil, 0, 1)
	toGlfwMouseButtonCallback(mouse.OnButtonChange)(nil, glfw.MouseButtonLeft, glfw.Press, 0)

	ctx := Context{Keyboard: keyboard, Mouse: mouse}
	ctx.Keyboard.Update()
	ctx.Mouse.Update()

	assert.True(t, ctx.Keyboard.IsKeyNewlyDown(glfw.KeySpace))
	assert.Equal(t, 5.0, ctx.Mouse.X())
	assert.Equal(t, 6.0, ctx.Mouse.Y())
	assert.Equal(t, 1.0, ctx.Mouse.ScrollDelta())
	assert.True(t, ctx.Mouse.LeftButtonNewlyDown())
}
