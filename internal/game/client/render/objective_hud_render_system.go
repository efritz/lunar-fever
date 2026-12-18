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
	objectiveHudWidth  = float32(250)
	objectiveHudHeight = float32(52)

	objectiveHudTextScale = float32(0.3)
)

// objectiveHudRenderSystem draws the objective in the top left corner of the window: what
// is asked of the player, and under it how many of the scientists are infected, uninfected, and dead. It is part of
// the interface, so it is drawn in the space of the window.
type objectiveHudRenderSystem struct {
	*client.GameContext

	// title is the line that says what is asked, which never changes, laid out once in Init.
	// shown is the count last drawn and progress its progress laid out, which is made
	// again only when the count is not what it was, so that a frame on which nobody has
	// been infected or died formats and lays out nothing.
	title    *rendering.PreparedText
	shown    world.Hosts
	progress *rendering.PreparedText

	// counted is the update that the hosts were last counted at. The scientists are counted
	// from the world at most once for each update, as nothing but an update can change who is
	// infected or alive, and not on every frame.
	counted uint64

	// patient is the line that names Patient Zero, laid out the first time the world has one, and
	// whose name never changes after that.
	patient *rendering.PreparedText
}

func NewObjectiveHudRenderSystem(ctx *client.GameContext) system.System {
	return &objectiveHudRenderSystem{GameContext: ctx}
}

func (s *objectiveHudRenderSystem) Init() {
	_, title, _ := objectiveHud()

	s.title = s.Font.Prepare(
		title.X, title.Y, world.ObjectiveText,
		rendering.WithTextScale(objectiveHudTextScale),
		rendering.WithTextColor(rendering.White),
	)
}

func (s *objectiveHudRenderSystem) Process(elapsedMs int64) {
	if s.progress != nil && s.counted == s.Updates {
		s.draw()
		return
	}

	s.counted = s.Updates

	if s.patient == nil {
		if name, ok := world.PatientZero(s.World); ok {
			_, _, _, patient := objectiveHudLines()
			s.patient = s.Font.Prepare(
				patient.X, patient.Y, name,
				rendering.WithTextScale(objectiveHudTextScale),
				rendering.WithTextColor(rendering.White),
			)
		}
	}

	if hosts := s.Hosts(); hosts != s.shown || s.progress == nil {
		s.shown = hosts

		_, _, progress := objectiveHud()
		s.progress = s.Font.Prepare(
			progress.X, progress.Y, hosts.Progress(),
			rendering.WithTextScale(objectiveHudTextScale),
			rendering.WithTextColor(rendering.White),
		)
	}

	s.draw()
}

// draw draws the plate and what is on it, as they are laid out.
func (s *objectiveHudRenderSystem) draw() {
	plate, _, _ := objectiveHud()

	s.SpriteBatch.Begin()
	fillRect(s.SpriteBatch, plate, healthBarBacking)
	s.SpriteBatch.DrawPrepared(s.title)
	s.SpriteBatch.DrawPrepared(s.progress)
	if s.patient != nil {
		s.SpriteBatch.DrawPrepared(s.patient)
	}
	s.SpriteBatch.End()
}

// objectiveHud returns where the objective is drawn in the window: the plate behind it,
// and the left end of the baseline of its first two lines.
func objectiveHud() (plate math.Rect, title, progress math.Vector) {
	plate, title, progress, _ = objectiveHudLines()
	return plate, title, progress
}

// objectiveHudLines is objectiveHud with the left end of the baseline of the line that names
// Patient Zero, under the other two.
func objectiveHudLines() (plate math.Rect, title, progress, patient math.Vector) {
	plate = math.Rect{
		Min: math.Vector{X: healthHudMargin, Y: healthHudMargin},
		Max: math.Vector{X: healthHudMargin + objectiveHudWidth, Y: healthHudMargin + objectiveHudHeight},
	}

	x := plate.Min.X + 2*healthHudPadding
	title = math.Vector{X: x, Y: plate.Min.Y + 20 - healthHudPadding}
	progress = math.Vector{X: x, Y: plate.Min.Y + 32 - healthHudPadding}
	patient = math.Vector{X: x, Y: plate.Max.Y - healthHudPadding - 2}

	return plate, title, progress, patient
}
