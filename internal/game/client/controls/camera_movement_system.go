package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/game/client"
)

// cameraMovementSystem lets the player look around the base with the arrow keys and the
// scroll wheel.
//
// It reads nothing while the panel of a locker's slots is open, which uses the arrow keys.
type cameraMovementSystem struct {
	controller *camera.Controller
	panel      *client.SlotPanel
}

func NewCameraMovementSystem(ctx *client.GameContext) system.System {
	return &cameraMovementSystem{
		controller: camera.NewController(ctx.Camera, ctx.Keyboard, ctx.Mouse),
		panel:      ctx.SlotPanel,
	}
}

func (s *cameraMovementSystem) Process(elapsedMs int64) {
	if s.panel.Open() {
		return
	}

	s.controller.Update(elapsedMs)
}
