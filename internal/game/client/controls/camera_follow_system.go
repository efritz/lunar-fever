package controls

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// cameraSwitchMs is how long the camera takes to ease to the body the player has moved into.
const cameraSwitchMs = 600

const (
	// cameraSpringOmega is the stiffness of the spring that the camera follows the body by, in
	// radians a second, and cameraSpringDamping how much it is damped, where one is no overshoot at
	// all. A body walking at its full speed is a little under a half a tile ahead of the middle of
	// the view (2 times the damping times the speed over the stiffness), and one that stops is
	// overshot by about an eighth of that, once, a few frames later. They are the client's numbers
	// and have no file or console.
	cameraSpringOmega   = float32(14)
	cameraSpringDamping = float32(0.55)

	// cameraSpringStepMs is the longest step the spring is worked out in, so that a long frame is
	// worked out as several short ones and not as one that the spring would overshoot wildly.
	cameraSpringStepMs = 8

	// cameraSnapDistance is how far a body can be from the middle of the view before the camera
	// jumps to it and does not follow: a switch to a far body, a map that has begun. A spring that
	// crossed that would be seen to fly.
	cameraSnapDistance = float32(10 * constants.TileSize)
)

// cameraSpring is the middle of the view, which follows what it is to look at as a spring
// does. It knows nothing of the camera, so it can be tested without one.
type cameraSpring struct {
	position math.Vector
	velocity math.Vector
	started  bool
}

// restart has the spring begin again where it is next told the target is, at rest.
func (c *cameraSpring) restart() {
	c.started = false
}

// follow moves the middle of the view toward a target over a length of time, and returns it. The
// first time after it begins, and when the target is further than cameraSnapDistance, it is the target.
func (c *cameraSpring) follow(target math.Vector, elapsedMs int64) math.Vector {
	if !c.started || target.Sub(c.position).Len() > cameraSnapDistance {
		c.position, c.velocity, c.started = target, math.Vector{}, true
		return c.position
	}

	for left := elapsedMs; left > 0; left -= cameraSpringStepMs {
		dt := float32(min(left, cameraSpringStepMs)) / 1000

		// A spring toward the target that is damped: the pull is the stiffness squared of how far
		// off it is, and the drag is twice the damping and the stiffness of how fast it goes
		pull := target.Sub(c.position).Muls(cameraSpringOmega * cameraSpringOmega)
		drag := c.velocity.Muls(2 * cameraSpringDamping * cameraSpringOmega)
		c.velocity = c.velocity.Add(pull.Sub(drag).Muls(dt))
		c.position = c.position.Add(c.velocity.Muls(dt))
	}

	return c.position
}

// cameraFollowSystem keeps the camera on the body the player holds, on every update, by a spring: it
// is a little behind a body that walks and a little past one that stops. When the player moves into
// another body the camera eases to it first, over cameraSwitchMs, and follows it from then on.
type cameraFollowSystem struct {
	*client.GameContext

	// easingMs is how much of the ease to a new body is left, during which the director moves
	// the camera and this system does not.
	easingMs int64

	spring cameraSpring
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
			center := s.spring.follow(physicsComponent.Body.CoverBound().Center(), elapsedMs)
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

	// The spring begins again where the ease ends, at rest
	s.spring.restart()
}
