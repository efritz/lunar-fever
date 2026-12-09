package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// suspicionMark is how the suspicion of an npc is drawn: a ring over its head that fills with the
// level, pale while the npc is wary and bright while it watches. A calm npc has none. There is
// no number: the player is meant to read from the world what a human saw, and the numbers are
// the debug overlay's (the suspicion display).
type suspicionMark struct {
	// Shown is false below Tuning.Suspicion.WaryAt, which draws nothing.
	Shown bool

	// Fill is how much of the ring is filled, from 0 to 1: the level over the most there is.
	Fill float32

	Color rendering.Color

	// Watching is true for an npc that watches, which also draws a line along the way it faces.
	Watching bool
}

const (
	// suspicionRise is how far above the middle of the npc the middle of the ring is: over the
	// bar of its health.
	suspicionRise = float32(44)

	// suspicionRadius and suspicionThickness are the size of the ring, and suspicionSegments how
	// many lines go to a whole turn of it.
	suspicionRadius    = float32(7)
	suspicionThickness = float32(3)
	suspicionSegments  = 20

	// watchLineLength and watchLineThickness are the size of the line that a watching npc draws
	// along the way it faces.
	watchLineLength    = float32(30)
	watchLineThickness = float32(2)
)

// Colors of the mark, placeholders: a pale yellow for wary and a bright orange-red for watching.
var (
	suspicionWaryColor  = rendering.Color{R: 1, G: 0.95, B: 0.6, A: 0.7}
	suspicionWatchColor = rendering.Color{R: 1, G: 0.35, B: 0.1, A: 1}
	suspicionBackColor  = rendering.Color{R: 0, G: 0, B: 0, A: 0.35}
)

// suspicionMarkAt returns how the mark of an npc is drawn, with the given points of suspicion and
// whether it is watching, under the numbers of the tuning.
func suspicionMarkAt(points int64, watching bool, tuning world.SuspicionTuning) suspicionMark {
	if points < tuning.WaryAt && !watching {
		return suspicionMark{}
	}

	mark := suspicionMark{
		Shown:    true,
		Fill:     max(0, min(1, float32(points)/float32(world.SuspicionMax))),
		Color:    suspicionWaryColor,
		Watching: watching,
	}
	if watching {
		mark.Color = suspicionWatchColor
	}

	return mark
}

// arcPoints returns the points of the arc of a ring about a center, from the top and clockwise, that
// is a fraction of a whole turn, with the given number of segments to a whole turn. A fraction
// that is no turn at all has none.
func arcPoints(center math.Vector, radius, fraction float32, segments int) []math.Vector {
	count := int(stdmath.Ceil(float64(fraction) * float64(segments)))
	if count <= 0 {
		return nil
	}

	points := make([]math.Vector, 0, count+1)
	for i := 0; i <= count; i++ {
		turn := min(fraction, float32(i)/float32(segments))
		angle := float64(turn)*2*stdmath.Pi - stdmath.Pi/2
		points = append(points, center.Add(math.Vector{X: float32(stdmath.Cos(angle)) * radius, Y: float32(stdmath.Sin(angle)) * radius}))
	}

	return points
}

// suspicionRenderSystem draws the mark of each npc in view whose suspicion shows. It keeps
// nothing: the levels are the world's, and a base of calm npcs draws nothing.
type suspicionRenderSystem struct {
	*client.GameContext
}

func NewSuspicionRenderSystem(ctx *client.GameContext) system.System {
	return &suspicionRenderSystem{GameContext: ctx}
}

func (s *suspicionRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()
	began := false

	for _, npc := range s.NpcCollection.Entities() {
		points := world.Suspicion(s.World, npc)
		_, watching := world.Watching(s.World, npc)

		mark := suspicionMarkAt(points, watching, s.Tuning.Suspicion)
		if !mark.Shown || s.Fallen(npc) || s.Infected(npc) {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
		if !ok {
			continue
		}

		position := physicsComponent.Body.Position
		center := math.Vector{X: position.X, Y: position.Y - suspicionRise}
		reach := suspicionRadius + watchLineLength
		if !view.Intersects(math.BoundsOf(position.Sub(math.Vector{X: reach, Y: reach}), position.Add(math.Vector{X: reach, Y: reach}))) {
			continue
		}

		if !began {
			s.SpriteBatch.Begin()
			began = true
		}

		s.drawRing(center, mark)

		if mark.Watching {
			facing := physicsComponent.Body.Rotation.Mul(math.Vector{X: 0, Y: -1})
			s.SpriteBatch.DrawLine(position, position.Add(facing.Muls(watchLineLength)), watchLineThickness, mark.Color)
		}
	}

	if began {
		s.SpriteBatch.End()
	}
}

// drawRing draws the whole ring dim and the filled part of it over that in the color of the mark.
func (s *suspicionRenderSystem) drawRing(center math.Vector, mark suspicionMark) {
	s.drawArc(center, 1, suspicionBackColor, suspicionThickness)
	s.drawArc(center, mark.Fill, mark.Color, suspicionThickness)
}

func (s *suspicionRenderSystem) drawArc(center math.Vector, fraction float32, color rendering.Color, thickness float32) {
	points := arcPoints(center, suspicionRadius, fraction, suspicionSegments)
	for i := 1; i < len(points); i++ {
		s.SpriteBatch.DrawLine(points[i-1], points[i], thickness, color)
	}
}
