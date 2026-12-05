package editor

import (
	"strconv"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// keyedTools is how many tools have a number key: the first ten, as the keyboard has ten
// digits. A tool after them is selected by its button alone.
const keyedTools = 10

// toolKey returns the key that selects the tool at an index of tools below keyedTools: the
// number drawn in the corner of its button.
func toolKey(i int) glfw.Key {
	// The tenth tool has the key after nine on the keyboard, which is zero
	if i == 9 {
		return glfw.Key0
	}

	return glfw.Key1 + glfw.Key(i)
}

const (
	toolbarX       = float32(8)
	toolbarY       = float32(8)
	toolbarPadding = float32(4)
	buttonSize     = float32(36)
	buttonGap      = float32(4)
	iconInset      = float32(8)
	toolbarWidth   = buttonSize + 2*toolbarPadding

	statusBarHeight = float32(24)
	statusBarY      = constants.DisplayHeight - statusBarHeight
	statusTextScale = float32(0.25)
)

var (
	panelColor          = rendering.Color{0, 0, 0, 0.7}
	buttonColor         = rendering.Color{1, 1, 1, 0.1}
	buttonHoverColor    = rendering.Color{1, 1, 1, 0.25}
	buttonSelectedColor = rendering.Color{0.2, 0.5, 1, 0.8}
	iconFloorColor      = rendering.Color{0.85, 0.85, 0.8, 1}
	iconGroundColor     = rendering.Color{0.85, 0.85, 0.8, 0.3}
	iconWallColor       = rendering.Color{1, 1, 1, 1}
	iconDoorColor       = rendering.Color{1, 0.85, 0.1, 1}
	iconFixtureColor    = rendering.Color{1, 0.45, 0.1, 1}
	dimTextColor        = rendering.Color{1, 1, 1, 0.6}
)

func toolbarHeight() float32 {
	return 2*toolbarPadding + float32(len(tools))*buttonSize + float32(len(tools)-1)*buttonGap
}

func buttonPosition(i int) (x, y float32) {
	return toolbarX + toolbarPadding, toolbarY + toolbarPadding + float32(i)*(buttonSize+buttonGap)
}

// isOverUI reports whether the given screen position is on the toolbar or the status bar,
// where the mouse does not act on the map.
func isOverUI(mx, my float32) bool {
	if my >= statusBarY {
		return true
	}

	return mx >= toolbarX && mx < toolbarX+toolbarWidth && my >= toolbarY && my < toolbarY+toolbarHeight()
}

// toolAt returns the index of the toolbar button at the given screen position.
func toolAt(mx, my float32) (int, bool) {
	for i := range tools {
		x, y := buttonPosition(i)
		if mx >= x && mx < x+buttonSize && my >= y && my < y+buttonSize {
			return i, true
		}
	}

	return 0, false
}

func (e *Editor) renderUI() {
	mx, my := float32(e.Mouse.X()), float32(e.Mouse.Y())
	hovered, isHovering := toolAt(mx, my)

	fill := func(x, y, w, h float32, color rendering.Color) { e.SpriteBatch.FillRect(x, y, w, h, color) }

	e.SpriteBatch.Begin()
	fill(toolbarX, toolbarY, toolbarWidth, toolbarHeight(), panelColor)
	fill(0, statusBarY, constants.DisplayWidth, statusBarHeight, panelColor)

	for i, t := range tools {
		x, y := buttonPosition(i)

		color := buttonColor
		if t == e.selected {
			color = buttonSelectedColor
		} else if isHovering && hovered == i {
			color = buttonHoverColor
		}
		fill(x, y, buttonSize, buttonSize, color)

		t.icon(fill, x+iconInset, y+iconInset, buttonSize-2*iconInset)
	}

	for i := range min(len(tools), keyedTools) {
		x, y := buttonPosition(i)
		e.SpriteBatch.DrawText(e.Font, x+2, y+10, strconv.Itoa((i+1)%10), rendering.WithTextColor(rendering.White), rendering.WithTextScale(0.2))
	}

	// Describe the tool under the mouse, or the selected one when the mouse is elsewhere.
	described := e.selected
	if isHovering {
		described = tools[hovered]
	}

	baseline := statusBarY + 17
	name := described.name + " tool"
	e.SpriteBatch.DrawText(e.Font, 10, baseline, name, rendering.WithTextColor(rendering.White), rendering.WithTextScale(statusTextScale))
	e.SpriteBatch.DrawText(e.Font, 10+e.Font.Width(name, statusTextScale)+12, baseline, described.hint, rendering.WithTextColor(dimTextColor), rendering.WithTextScale(statusTextScale))

	status, statusColor := "Saved", dimTextColor
	if e.dirty {
		status, statusColor = "Unsaved changes", iconDoorColor
	}
	keys, keysColor := "Cmd+Z undo   Cmd+Y redo   Cmd+S save   Esc menu", dimTextColor
	if message := e.saveFailure(); message != "" {
		keys, keysColor = message, iconDoorColor
	}
	statusX := constants.DisplayWidth - 10 - e.Font.Width(status, statusTextScale)
	e.SpriteBatch.DrawText(e.Font, statusX, baseline, status, rendering.WithTextColor(statusColor), rendering.WithTextScale(statusTextScale))
	keys = fitText(e.Font, keys, statusTextScale, statusX-16-10)
	e.SpriteBatch.DrawText(e.Font, statusX-16-e.Font.Width(keys, statusTextScale), baseline, keys, rendering.WithTextColor(keysColor), rendering.WithTextScale(statusTextScale))
	e.SpriteBatch.End()
}

// saveFailure says why the last save failed, for the status bar, and is empty when it did
// not.
func (e *Editor) saveFailure() string {
	if e.saveErr == nil {
		return ""
	}

	return "Save failed: " + e.saveErr.Error()
}

// fitText cuts text from the front, and puts an ellipsis there, until it is no wider than
// the given width: the end of an error is what says what went wrong.
func fitText(font *rendering.Font, text string, scale, width float32) string {
	if font.Width(text, scale) <= width {
		return text
	}

	runes := []rune(text)
	for len(runes) > 1 {
		runes = runes[1:]
		if candidate := "..." + string(runes); font.Width(candidate, scale) <= width {
			return candidate
		}
	}

	return ""
}
