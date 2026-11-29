package client

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
)

// cameraMovementSystem lets the player look around the base with the arrow keys and the
// scroll wheel.
type cameraMovementSystem struct {
	controller *camera.Controller
}

func NewCameraMovementSystem(ctx *GameContext) system.System {
	return &cameraMovementSystem{controller: camera.NewController(ctx.Camera, ctx.Keyboard, ctx.Mouse)}
}

func (s *cameraMovementSystem) Process(elapsedMs int64) {
	s.controller.Update(elapsedMs)
}
