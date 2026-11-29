package editor

import (
	"strconv"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/go-gl/glfw/v3.2/glfw"
)

type tool struct {
	palette Palette
	name    string
	hint    string
	key     glfw.Key
}

// tools lists the toolbar buttons from top to bottom. Each is selected by clicking it or by
// pressing the number drawn in its corner.
var tools = []tool{
	{FLOOR_TOOL, "Floor", "Drag over empty space to add floor, or over floor to remove it", glfw.Key1},
	{VWALL_TOOL, "Vertical wall", "Click the edge between two floor tiles to add or remove a wall", glfw.Key2},
	{HWALL_TOOL, "Horizontal wall", "Click the edge between two floor tiles to add or remove a wall", glfw.Key3},
	{VDOOR_TOOL, "Vertical door", "Click a wall to make it a door, or a door to make it a wall", glfw.Key4},
	{HDOOR_TOOL, "Horizontal door", "Click a wall to make it a door, or a door to make it a wall", glfw.Key5},
	{FIXTURE_TOOL, "Fixture", "Click floor to place a bench, or the top of a bench to remove it", glfw.Key6},
}

const (
	toolbarX       = float32(8)
	toolbarY       = float32(8)
	toolbarPadding = float32(4)
	buttonSize     = float32(40)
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

func (e *Editor) selectedTool() tool {
	for _, t := range tools {
		if t.palette == e.selected {
			return t
		}
	}

	return tools[0]
}

func (e *Editor) renderUI() {
	mx, my := float32(e.Mouse.X()), float32(e.Mouse.Y())
	hovered, isHovering := toolAt(mx, my)

	rect := func(x, y, w, h float32, color rendering.Color) {
		e.SpriteBatch.Draw(e.texture, x, y, w, h, rendering.WithColor(color))
	}

	e.SpriteBatch.Begin()
	rect(toolbarX, toolbarY, toolbarWidth, toolbarHeight(), panelColor)
	rect(0, statusBarY, constants.DisplayWidth, statusBarHeight, panelColor)

	for i, t := range tools {
		x, y := buttonPosition(i)

		color := buttonColor
		if t.palette == e.selected {
			color = buttonSelectedColor
		} else if isHovering && hovered == i {
			color = buttonHoverColor
		}
		rect(x, y, buttonSize, buttonSize, color)

		// Each icon is a floor tile with the piece that the tool places drawn over it.
		var (
			ix, iy = x + iconInset, y + iconInset
			size   = buttonSize - 2*iconInset
			bar    = float32(4)
			mid    = (size - bar) / 2
		)

		switch t.palette {
		case FLOOR_TOOL:
			rect(ix, iy, size, size, iconFloorColor)
		case VWALL_TOOL:
			rect(ix, iy, size, size, iconGroundColor)
			rect(ix+mid, iy, bar, size, iconWallColor)
		case HWALL_TOOL:
			rect(ix, iy, size, size, iconGroundColor)
			rect(ix, iy+mid, size, bar, iconWallColor)
		case VDOOR_TOOL:
			rect(ix, iy, size, size, iconGroundColor)
			rect(ix+mid, iy, bar, size, iconWallColor)
			rect(ix+mid, iy+size/4, bar, size/2, iconDoorColor)
		case HDOOR_TOOL:
			rect(ix, iy, size, size, iconGroundColor)
			rect(ix, iy+mid, size, bar, iconWallColor)
			rect(ix+size/4, iy+mid, size/2, bar, iconDoorColor)
		case FIXTURE_TOOL:
			rect(ix, iy, size, size, iconGroundColor)
			rect(ix+size/4, iy+2, size/2, size-4, iconFixtureColor)
		}
	}
	e.SpriteBatch.End()

	for i := range tools {
		x, y := buttonPosition(i)
		e.Font.Printf(x+2, y+10, strconv.Itoa(i+1), rendering.WithTextColor(rendering.White), rendering.WithTextScale(0.2))
	}

	// Describe the tool under the mouse, or the selected one when the mouse is elsewhere.
	described := e.selectedTool()
	if isHovering {
		described = tools[hovered]
	}

	baseline := statusBarY + 17
	name := described.name + " tool"
	e.Font.Printf(10, baseline, name, rendering.WithTextColor(rendering.White), rendering.WithTextScale(statusTextScale))
	e.Font.Printf(10+e.Font.Width(name, statusTextScale)+12, baseline, described.hint, rendering.WithTextColor(dimTextColor), rendering.WithTextScale(statusTextScale))

	status, statusColor := "Saved", dimTextColor
	if e.dirty {
		status, statusColor = "Unsaved changes", iconDoorColor
	}
	keys := "Cmd+Z undo   Cmd+Y redo   Cmd+S save   Esc menu"
	statusX := constants.DisplayWidth - 10 - e.Font.Width(status, statusTextScale)
	e.Font.Printf(statusX, baseline, status, rendering.WithTextColor(statusColor), rendering.WithTextScale(statusTextScale))
	e.Font.Printf(statusX-16-e.Font.Width(keys, statusTextScale), baseline, keys, rendering.WithTextColor(dimTextColor), rendering.WithTextScale(statusTextScale))
}
