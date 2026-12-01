package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// objectiveHudWidth and objectiveHudHeight are the size of the plate, which stands
	// healthHudMargin from the left and top of the window.
	objectiveHudWidth  = float32(150)
	objectiveHudHeight = float32(40)

	objectiveHudTextScale = float32(0.3)
)

// objectiveHudDone is the color of the progress once the objective is complete.
var objectiveHudDone = rendering.Color{0.45, 0.85, 0.4, 1}

// objectiveHudRenderSystem draws the objective in the top left corner of the window: what
// is asked of the player, and under it how many of the npcs are still alive. It is part of
// the interface, so it is drawn in the space of the window.
type objectiveHudRenderSystem struct {
	*client.GameContext

	// shown is the objective last drawn and text its progress, kept so that a frame on
	// which nobody has died formats nothing.
	shown world.Objective
	text  string
}

func NewObjectiveHudRenderSystem(ctx *client.GameContext) system.System {
	return &objectiveHudRenderSystem{GameContext: ctx}
}

func (s *objectiveHudRenderSystem) Process(elapsedMs int64) {
	if objective := s.Objective(); objective != s.shown || s.text == "" {
		s.shown, s.text = objective, objective.Progress()
	}

	color := rendering.White
	if s.shown.Complete() {
		color = objectiveHudDone
	}

	plate, title, progress := objectiveHud()

	s.SpriteBatch.Begin()
	fillRect(s.SpriteBatch, plate, healthBarBacking)
	s.SpriteBatch.DrawText(
		s.Font, title.X, title.Y, world.ObjectiveText,
		rendering.WithTextScale(objectiveHudTextScale),
		rendering.WithTextColor(rendering.White),
	)
	s.SpriteBatch.DrawText(
		s.Font, progress.X, progress.Y, s.text,
		rendering.WithTextScale(objectiveHudTextScale),
		rendering.WithTextColor(color),
	)
	s.SpriteBatch.End()
}

// objectiveHud returns where the objective is drawn in the window: the plate behind it,
// and the left end of the baseline of each of its two lines.
func objectiveHud() (plate math.Rect, title, progress math.Vector) {
	plate = math.Rect{
		Min: math.Vector{X: healthHudMargin, Y: healthHudMargin},
		Max: math.Vector{X: healthHudMargin + objectiveHudWidth, Y: healthHudMargin + objectiveHudHeight},
	}

	x := plate.Min.X + 2*healthHudPadding
	title = math.Vector{X: x, Y: plate.Min.Y + objectiveHudHeight/2 - healthHudPadding}
	progress = math.Vector{X: x, Y: plate.Max.Y - healthHudPadding - 2}

	return plate, title, progress
}
