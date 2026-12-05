package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

const (
	// switchMarkerSides is how many sides the ring of the marker has, switchMarkerRadius how
	// far from the middle of the body it is, and switchMarkerThickness how thick its line is.
	// It stands clear of the body, which reaches AgentApothem from its middle.
	switchMarkerSides     = 12
	switchMarkerRadius    = constants.AgentApothem + 6
	switchMarkerThickness = float32(2)
)

// switchMarkerColor is the color of the ring. It is a placeholder.
var switchMarkerColor = rendering.Color{0.6, 0.9, 0.2, 0.9}

// switchMarker returns the corners of the ring that is drawn around a body whose middle is at
// the given position, in the order they are joined.
func switchMarker(center math.Vector) [switchMarkerSides]math.Vector {
	var corners [switchMarkerSides]math.Vector
	for i := range corners {
		angle := 2 * stdmath.Pi * float64(i) / switchMarkerSides
		corners[i] = math.Vector{
			X: center.X + switchMarkerRadius*float32(stdmath.Cos(angle)),
			Y: center.Y + switchMarkerRadius*float32(stdmath.Sin(angle)),
		}
	}

	return corners
}

// switchMarkerRenderSystem draws a ring around each body that the player could switch to: the
// scientists that are infected and alive, other than the one the player is.
type switchMarkerRenderSystem struct {
	*client.GameContext
}

func NewSwitchMarkerRenderSystem(ctx *client.GameContext) system.System {
	return &switchMarkerRenderSystem{GameContext: ctx}
}

func (s *switchMarkerRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()
	controlled, _ := s.Controlled()

	s.SpriteBatch.Begin()

	for _, entity := range s.ScientistCollection.Entities() {
		if entity == controlled || s.Fallen(entity) || !s.Infected(entity) {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		center := physicsComponent.Body.Position
		if !view.Intersects(math.BoundsOf(
			math.Vector{X: center.X - switchMarkerRadius, Y: center.Y - switchMarkerRadius},
			math.Vector{X: center.X + switchMarkerRadius, Y: center.Y + switchMarkerRadius},
		)) {
			continue
		}

		corners := switchMarker(center)
		for i, corner := range corners {
			s.SpriteBatch.DrawLine(corner, corners[(i+1)%len(corners)], switchMarkerThickness, switchMarkerColor)
		}
	}

	s.SpriteBatch.End()
}
