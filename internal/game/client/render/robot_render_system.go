package render

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// robotHalfSize is half the width the sprite of a robot is drawn at: its round body reaches a
// pixel past the octagon of its collider, which the sprite draws as a circle.
const robotHalfSize = float32(constants.RobotApothem + 1)

// robotRenderSystem draws each robot vacuum as the sprite of its item (maps.ItemRobot), turned as
// its body is, so that the sensor at its front shows the way it goes. With no sprite it is a square
// of the color of its item.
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

		x, y, half := body.Position.X-robotHalfSize, body.Position.Y-robotHalfSize, robotHalfSize
		if hasTexture {
			s.SpriteBatch.Draw(texture, x, y, 2*half, 2*half, rendering.WithOrigin(half, half), rendering.WithRotation(body.Orient))
		} else {
			s.SpriteBatch.FillRect(x, y, 2*half, 2*half, maprender.ItemColor(maps.ItemRobot), rendering.WithOrigin(half, half), rendering.WithRotation(body.Orient))
		}
	}

	s.SpriteBatch.End()
}
