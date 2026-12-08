package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// cameraMovementSystem lets the player zoom with the scroll wheel. The camera does not pan: it
// follows the player (cameraFollowSystem).
type cameraMovementSystem struct {
	controller *camera.Controller
}

func NewCameraMovementSystem(ctx *client.GameContext) system.System {
	return &cameraMovementSystem{
		controller: camera.NewController(ctx.Camera, ctx.Keyboard, ctx.Mouse),
	}
}

func (s *cameraMovementSystem) Process(elapsedMs int64) {
	s.controller.Zoom()
}
