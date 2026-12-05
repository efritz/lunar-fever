package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// controlsHudGap is the room between the objective and the legend under it, and
	// controlsHudWidth the width of its plate.
	controlsHudGap   = float32(4)
	controlsHudWidth = float32(180)

	// controlsHudLine is the height of a line of the legend, and controlsHudKeyWidth the
	// room kept on each line for the key, left of what it does.
	controlsHudLine     = float32(14)
	controlsHudKeyWidth = float32(56)

	controlsHudTextScale = float32(0.25)
)

// controlsHudKeyColor is the color of the keys of the legend, beside what each does in white.
var controlsHudKeyColor = rendering.Color{1, 0.85, 0.1, 1}

// control is a line of the legend: a key, and what it does.
type control struct {
	key  string
	does string
}

// controls returns the lines of the legend, from the top. They are the keys a player plays
// with (docs/explanation/client.md): the keys of the debug overlay are not among them. A key that is
// added to the game, or changed, is added or changed here.
func controls() []control {
	return []control{
		{"WASD", "Walk, or drive the rover"},
		{"Shift", "Walk faster"},
		{"Mouse", "Face that way"},
		{"Hold E", "Choose what to do"},
		{"Q", "Drop the last item"},
		{"F", "Launch a spore"},
		{"Click", "Send the scientists"},
		{"Space", "Camera to the player"},
		{"Arrows", "Move the camera"},
		{"Wheel", "Zoom"},
		{"Tab", "Objective"},
		{"Esc", "Pause"},
	}
}

// controlsHudRenderSystem draws a legend of the controls in the top left corner of the
// window, under the objective: a line for each key and what it does. It is part of the
// interface, so it is drawn in the space of the window.
type controlsHudRenderSystem struct {
	*client.GameContext

	controls []control

	// plate is where the legend is, and lines the text of each of its lines, a key and then
	// what it does. None of it changes, so it is laid out once, in Init, where the font is.
	plate math.Rect
	lines []*rendering.PreparedText
}

func NewControlsHudRenderSystem(ctx *client.GameContext) system.System {
	return &controlsHudRenderSystem{GameContext: ctx, controls: controls()}
}

func (s *controlsHudRenderSystem) Init() {
	s.plate = controlsHud(len(s.controls))

	for i, control := range s.controls {
		key, does := controlsHudLineAt(s.plate, i)

		s.lines = append(s.lines,
			s.Font.Prepare(
				key.X, key.Y, control.key,
				rendering.WithTextScale(controlsHudTextScale),
				rendering.WithTextColor(controlsHudKeyColor),
			),
			s.Font.Prepare(
				does.X, does.Y, control.does,
				rendering.WithTextScale(controlsHudTextScale),
				rendering.WithTextColor(rendering.White),
			),
		)
	}
}

func (s *controlsHudRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()
	fillRect(s.SpriteBatch, s.plate, healthBarBacking)

	for _, line := range s.lines {
		s.SpriteBatch.DrawPrepared(line)
	}

	s.SpriteBatch.End()
}

// controlsHud returns the plate behind a legend of so many lines, which stands under the
// objective and as far from the left of the window.
func controlsHud(lines int) math.Rect {
	objective, _, _ := objectiveHud()
	top := objective.Max.Y + controlsHudGap

	return math.Rect{
		Min: math.Vector{X: objective.Min.X, Y: top},
		Max: math.Vector{X: objective.Min.X + controlsHudWidth, Y: top + float32(lines)*controlsHudLine + 2*healthHudPadding},
	}
}

// controlsHudLineAt returns the left end of the baseline of the key and of what it does,
// on a line of the legend counted from the top.
func controlsHudLineAt(plate math.Rect, line int) (key, does math.Vector) {
	x := plate.Min.X + 2*healthHudPadding
	y := plate.Min.Y + healthHudPadding + float32(line+1)*controlsHudLine - 3

	return math.Vector{X: x, Y: y}, math.Vector{X: x + controlsHudKeyWidth, Y: y}
}
