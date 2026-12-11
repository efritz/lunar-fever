package render

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

const (
	// robotHalfSize is half the width the sprite of a robot is drawn at: its round body reaches a
	// pixel past the octagon of its collider, which the sprite draws as a circle.
	robotHalfSize = float32(constants.RobotApothem + 1)

	// robotWreckHalfSize is half the width the sprite of a wreck is drawn at, a pixel to a unit as
	// the robot is: its pieces lie a little apart, round where the robot was.
	robotWreckHalfSize = float32(20)
)

// robotLook is what a robot is drawn as: whole, or as its wreck once it has been destroyed, and
// how far from its middle the sprite reaches.
type robotLook struct {
	Wreck bool
	Half  float32
}

// robotLookOf returns what a robot is drawn as.
func robotLookOf(ctx *world.World, robot entity.Entity) robotLook {
	if ctx.Wrecked(robot) {
		return robotLook{Wreck: true, Half: robotWreckHalfSize}
	}

	return robotLook{Half: robotHalfSize}
}

// robotRenderSystem draws each robot vacuum as the sprite of its item (maps.ItemRobot), turned as
// its body is, so that the sensor at its front shows the way it goes, and one that has been
// destroyed as its wreck (sprites.Set.RobotWreck), turned as it was. With no sprite a robot is a
// square of the color of its item.
type robotRenderSystem struct {
	*client.GameContext
}

func NewRobotRenderSystem(ctx *client.GameContext) system.System {
	return &robotRenderSystem{GameContext: ctx}
}

func (s *robotRenderSystem) Process(elapsedMs int64) {
	robots := s.RobotCollection.Entities()
	if len(robots) == 0 {
		return
	}

	view := s.Camera.Bounds()
	texture, hasTexture := s.Sprites.Item(maps.ItemRobot)

	s.SpriteBatch.Begin()

	for _, robot := range robots {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(robot)
		if !ok {
			continue
		}

		body := physicsComponent.Body
		if !view.Intersects(body.CoverBound()) {
			continue
		}

		look := robotLookOf(s.World, robot)
		x, y, half := body.Position.X-look.Half, body.Position.Y-look.Half, look.Half
		origin, rotation := rendering.WithOrigin(half, half), rendering.WithRotation(body.Orient)

		switch {
		case look.Wreck && s.Sprites != nil:
			s.SpriteBatch.Draw(s.Sprites.RobotWreck, x, y, 2*half, 2*half, origin, rotation)
		case hasTexture:
			s.SpriteBatch.Draw(texture, x, y, 2*half, 2*half, origin, rotation)
		default:
			s.SpriteBatch.FillRect(x, y, 2*half, 2*half, maprender.ItemColor(maps.ItemRobot), origin, rotation)
		}
	}

	s.SpriteBatch.End()
}
