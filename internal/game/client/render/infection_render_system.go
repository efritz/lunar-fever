package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// infectionBeam is how the line between the infecting body and the one it infects is drawn
// when the infection is a given part of the way done (from zero to one): it grows from a
// faint thin line to a bright thick one, and a ring about the target closes in as it fills.
type infectionBeam struct {
	Color       rendering.Color
	Thickness   float32
	PulseRadius float32
}

const (
	// infectionPulseFar and infectionPulseNear are the radius of the ring about the target
	// at the start of the infection and at the end of it. It ends at the body.
	infectionPulseFar  = float32(constants.AgentApothem * 2)
	infectionPulseNear = float32(constants.AgentApothem)
)

// infectionColor is the color of the beam at its brightest. It is a placeholder.
var infectionColor = rendering.Color{0.6, 0.9, 0.2, 1}

// beamAt returns how the beam is drawn at a progress, which is held between zero and one.
func beamAt(progress float32) infectionBeam {
	progress = max(0, min(1, progress))

	color := infectionColor
	color.A = 0.15 + 0.85*progress

	return infectionBeam{
		Color:       color,
		Thickness:   1 + 3*progress,
		PulseRadius: infectionPulseFar + (infectionPulseNear-infectionPulseFar)*progress,
	}
}

// infectionRenderSystem draws the infection that is under way: a line from the controlled
// body to the one it infects, and a ring about that one. It keeps nothing: the world says
// what is under way (World.Infecting) on every frame.
type infectionRenderSystem struct {
	*client.GameContext
}

func NewInfectionRenderSystem(ctx *client.GameContext) system.System {
	return &infectionRenderSystem{GameContext: ctx}
}

func (s *infectionRenderSystem) Process(elapsedMs int64) {
	infecting, ok := s.Infecting()
	if !ok {
		return
	}

	from, ok := s.PhysicsComponentManager.GetComponent(infecting.Source)
	if !ok {
		return
	}

	to, ok := s.PhysicsComponentManager.GetComponent(infecting.Target)
	if !ok {
		return
	}

	start, end := from.Body.Position, to.Body.Position
	if !s.Camera.Bounds().Intersects(math.BoundsOf(start, end)) {
		return
	}

	beam := beamAt(infecting.Progress())

	s.SpriteBatch.Begin()
	s.SpriteBatch.DrawLine(start, end, beam.Thickness, beam.Color)

	corners := switchMarker(end)
	scale := beam.PulseRadius / switchMarkerRadius
	for i := range corners {
		corners[i] = end.Add(corners[i].Sub(end).Muls(scale))
	}
	for i, corner := range corners {
		s.SpriteBatch.DrawLine(corner, corners[(i+1)%len(corners)], beam.Thickness, beam.Color)
	}

	s.SpriteBatch.End()
}
