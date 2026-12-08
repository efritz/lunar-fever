package render

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// objectRimWidth is how far the rim of an object reaches in from its edge.
const objectRimWidth = float32(3)

// objectRimColor is the color of the rim of every object, around the color of its kind.
var objectRimColor = rendering.Color{0.12, 0.12, 0.14, 1}

// objectItem returns the kind of item that an object is, which the editor places it as and
// whose sprite and color it has. The beacon is placed by the default map alone, so it is none.
func objectItem(kind world.ObjectKind) (maps.ItemKind, bool) {
	switch kind {
	case world.ObjectCharge:
		return maps.ItemCharge, true
	case world.ObjectCase:
		return maps.ItemCase, true
	case world.ObjectBadge:
		return maps.ItemBadge, true
	case world.ObjectKeycard:
		return maps.ItemKeycard, true
	case world.ObjectCrate:
		return maps.ItemCrate, true
	case world.ObjectSuit:
		return maps.ItemSuit, true
	case world.ObjectCanister:
		return maps.ItemCanister, true
	default:
		return 0, false
	}
}

// objectColor returns the color that a kind of object is drawn in, on the floor and in the
// inventory. An object that is an item has the color of that item in the editor.
func objectColor(kind world.ObjectKind) rendering.Color {
	if item, ok := objectItem(kind); ok {
		return maprender.ItemColor(item)
	}

	switch kind {
	case world.ObjectBeacon:
		return rendering.Color{0.2, 0.8, 0.8, 1}
	default:
		return rendering.Color{0.7, 0.7, 0.7, 1}
	}
}

const (
	// armedBlinkMs is how long a blink of an armed charge lasts, lit and then not, and
	// armedLastBlinkMs how long each lasts once armedLastMs or less is left of its fuse.
	armedBlinkMs     = int64(500)
	armedLastBlinkMs = int64(125)
	armedLastMs      = int64(1000)
)

// armedColor is the color an armed charge is lit in.
var armedColor = rendering.Color{1, 0.12, 0.08, 1}

// armedLit returns true if an armed charge with so much of its fuse left is lit. It blinks,
// and faster in the last of its fuse, so that how soon it goes off can be read from it. It
// is worked out from the fuse and not from the time that has passed for what is drawn, so
// that it slows with the fuse under the radial menu.
func armedLit(fuseMs int64) bool {
	blink := armedBlinkMs
	if fuseMs <= armedLastMs {
		blink = armedLastBlinkMs
	}

	return fuseMs%blink >= blink/2
}

// objectFill returns the color that the inside of an object on the floor is drawn in: that
// of its kind, or the color of an armed charge while it is lit.
func objectFill(objectComponent *world.ObjectComponent) rendering.Color {
	if objectComponent.Armed && armedLit(objectComponent.FuseMs) {
		return armedColor
	}

	return objectColor(objectComponent.Kind)
}

// objectRenderSystem draws each object that lies on the floor, turned as its body is: a charge,
// case, badge, or keycard as the sprite of its item, and any other as a square of the color of its kind with a
// dark rim. An armed charge blinks. An object that
// is carried has no body and is not drawn here: the inventory shows it.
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

		if item, ok := objectItem(objectComponent.Kind); ok {
			if texture, ok := s.Sprites.Item(item); ok {
				// The sprite has a rim of its own, and an armed charge shows its blink as
				// a square of red behind it.
				half := objectComponent.Kind.HalfSize()
				if objectFill(objectComponent) == armedColor {
					s.fillSquare(body.Position.X, body.Position.Y, half, body.Orient, armedColor)
				}
				s.SpriteBatch.Draw(
					texture,
					body.Position.X-half, body.Position.Y-half,
					2*half, 2*half,
					rendering.WithOrigin(half, half),
					rendering.WithRotation(body.Orient),
				)

				continue
			}
		}

		half := objectComponent.Kind.HalfSize()
		s.fillSquare(body.Position.X, body.Position.Y, half, body.Orient, objectRimColor)
		s.fillSquare(body.Position.X, body.Position.Y, half-objectRimWidth, body.Orient, objectFill(objectComponent))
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
