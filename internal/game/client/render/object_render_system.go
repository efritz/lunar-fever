package render

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// objectRimWidth is how far the rim of an object reaches in from its edge.
const objectRimWidth = float32(3)

// objectRimColor is the color of the rim of every object, around the color of its kind.
var objectRimColor = rendering.Color{0.12, 0.12, 0.14, 1}

// objectColor returns the color that a kind of object is drawn in, on the floor and in the
// inventory.
func objectColor(kind world.ObjectKind) rendering.Color {
	switch kind {
	case world.ObjectCharge:
		return rendering.Color{0.95, 0.55, 0.1, 1}
	default:
		return rendering.Color{0.7, 0.7, 0.7, 1}
	}
}

// objectRenderSystem draws each object that lies on the floor, as a square of the color of
// its kind with a dark rim, turned as its body is. An object that is carried has no body
// and is not drawn here: the inventory shows it.
type objectRenderSystem struct {
	*client.GameContext
}

func NewObjectRenderSystem(ctx *client.GameContext) system.System {
	return &objectRenderSystem{GameContext: ctx}
}

func (s *objectRenderSystem) Process(elapsedMs int64) {
	view := s.Camera.Bounds()

	s.SpriteBatch.Begin()

	for _, entity := range s.ObjectCollection.Entities() {
		objectComponent, ok := s.ObjectComponentManager.GetComponent(entity)
		if !ok {
			continue
		}
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		body := physicsComponent.Body
		if !view.Intersects(body.CoverBound()) {
			continue
		}

		s.fillSquare(body.Position.X, body.Position.Y, world.ObjectHalfSize, body.Orient, objectRimColor)
		s.fillSquare(body.Position.X, body.Position.Y, world.ObjectHalfSize-objectRimWidth, body.Orient, objectColor(objectComponent.Kind))
	}

	s.SpriteBatch.End()
}

// fillSquare fills a square whose middle is at (x, y), turned about its middle.
func (s *objectRenderSystem) fillSquare(x, y, half, orient float32, color rendering.Color) {
	s.SpriteBatch.FillRect(
		x-half, y-half, 2*half, 2*half, color,
		rendering.WithOrigin(half, half),
		rendering.WithRotation(orient),
	)
}
