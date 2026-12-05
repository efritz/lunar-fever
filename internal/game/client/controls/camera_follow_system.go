package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// cameraSwitchMs is how long the camera takes to ease to the body the player has moved into.
const cameraSwitchMs = 600

// cameraFollowSystem eases the camera to the body that the player moves into. The camera
// does not otherwise follow the player: the arrow keys move it, and the space bar centers it.
// It does nothing from one update to the next, and acts when the world announces a switch.
type cameraFollowSystem struct {
	*client.GameContext
}

func NewCameraFollowSystem(ctx *client.GameContext) system.System {
	return &cameraFollowSystem{GameContext: ctx}
}

func (s *cameraFollowSystem) Init() {
	s.EntityPossessed.Subscribe(s.onPossessed)
}

func (s *cameraFollowSystem) Process(elapsedMs int64) {}

func (s *cameraFollowSystem) onPossessed(e world.EntityPossessedEvent) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e.To)
	if !ok {
		return
	}

	center := physicsComponent.Body.CoverBound().Center()
	s.CameraDirector.LookAt(center.X, center.Y, cameraSwitchMs)
}
