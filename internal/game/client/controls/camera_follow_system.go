package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// cameraSwitchMs is how long the camera takes to ease to the body the player has moved into.
const cameraSwitchMs = 600

// cameraFollowSystem keeps the camera on the body the player holds, on every update. When the
// player moves into another body the camera eases to it first, over cameraSwitchMs, and
// follows it from then on.
type cameraFollowSystem struct {
	*client.GameContext

	// easingMs is how much of the ease to a new body is left, during which the director moves
	// the camera and this system does not.
	easingMs int64
}

func NewCameraFollowSystem(ctx *client.GameContext) system.System {
	return &cameraFollowSystem{GameContext: ctx}
}

func (s *cameraFollowSystem) Init() {
	s.EntityPossessed.Subscribe(s.onPossessed)
}

func (s *cameraFollowSystem) Process(elapsedMs int64) {
	if s.easingMs > 0 {
		s.easingMs -= elapsedMs
		return
	}

	for _, player := range s.PlayerCollection.Entities() {
		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(player); ok {
			center := physicsComponent.Body.CoverBound().Center()
			s.Camera.LookAt(center.X, center.Y)
		}
	}
}

func (s *cameraFollowSystem) onPossessed(e world.EntityPossessedEvent) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e.To)
	if !ok {
		return
	}

	center := physicsComponent.Body.CoverBound().Center()
	s.CameraDirector.LookAt(center.X, center.Y, cameraSwitchMs)
	s.easingMs = cameraSwitchMs
}
