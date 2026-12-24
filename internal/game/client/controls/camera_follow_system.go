package controls

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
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
//
// While a cutscene holds the camera (World.SceneCamera) it is the scene's instead: each camera step
// is eased to over the step's time and then followed, a body by the spring and a tile held still.
// When the scene lets it go the camera eases back to the held body over cameraSwitchMs, or, when the
// scene was skipped, is there at once.
type cameraFollowSystem struct {
	*client.GameContext

	// easingMs is how much of the ease to a new body is left, during which the director moves
	// the camera and this system does not.
	easingMs int64

	// scene is the camera step of a cutscene that the camera was last handed, while held is true,
	// and skipped says that the scene that held it was skipped.
	scene   world.SceneCamera
	held    bool
	skipped bool

	spring cameraSpring
}

func NewCameraFollowSystem(ctx *client.GameContext) system.System {
	return &cameraFollowSystem{GameContext: ctx}
}

func (s *cameraFollowSystem) Init() {
	s.EntityPossessed.Subscribe(s.onPossessed)
	s.SceneEnded.Subscribe(s.onSceneEnded)
}

func (s *cameraFollowSystem) Process(elapsedMs int64) {
	target, ok := s.target()
	if !ok {
		return
	}

	if s.easingMs > 0 {
		s.easingMs -= elapsedMs
		return
	}

	center := s.spring.follow(target, elapsedMs)
	s.Camera.LookAt(center.X, center.Y)
}

// target returns the point that the camera is to follow on this update, and false where there is
// none. It hands the camera to a cutscene, and back, as the scene asks.
func (s *cameraFollowSystem) target() (math.Vector, bool) {
	if camera, ok := s.SceneCamera(); ok {
		point, found := s.scenePoint(camera)
		if !s.held || camera != s.scene {
			s.scene, s.held = camera, true
			if found {
				s.easeTo(point, camera.EaseMs)
			}
		}

		return point, found
	}

	point, found := s.heldBody()
	if s.held {
		s.held = false
		if s.skipped {
			// A skip brings the camera back at once: the ease under way is let go, and the spring
			// begins again at the body
			s.skipped = false
			s.easingMs = 0
			s.CameraDirector.LookAt(point.X, point.Y, 0)
			s.spring.restart()
		} else if found {
			s.easeTo(point, cameraSwitchMs)
		}
	}

	return point, found
}

// easeTo has the director ease the camera to a point over timeMs, after which the spring begins
// again there, at rest.
func (s *cameraFollowSystem) easeTo(point math.Vector, timeMs int64) {
	s.CameraDirector.LookAt(point.X, point.Y, timeMs)
	s.easingMs = timeMs
	s.spring.restart()
}

// heldBody returns the middle of the body the player holds.
func (s *cameraFollowSystem) heldBody() (math.Vector, bool) {
	for _, player := range s.PlayerCollection.Entities() {
		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(player); ok {
			return physicsComponent.Body.CoverBound().Center(), true
		}
	}

	return math.Vector{}, false
}

// scenePoint returns where a cutscene's camera step looks: the middle of its body, or of its tile.
func (s *cameraFollowSystem) scenePoint(camera world.SceneCamera) (math.Vector, bool) {
	if !camera.HasTarget {
		return maps.TileCenter(camera.Tile.Row, camera.Tile.Col), true
	}

	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(camera.Target)
	if !ok {
		return math.Vector{}, false
	}

	return physicsComponent.Body.CoverBound().Center(), true
}

func (s *cameraFollowSystem) onPossessed(e world.EntityPossessedEvent) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e.To)
	if !ok {
		return
	}

	center := physicsComponent.Body.CoverBound().Center()
	s.easeTo(center, cameraSwitchMs)
}

func (s *cameraFollowSystem) onSceneEnded(e world.SceneEndedEvent) {
	if s.held && e.Skipped && e.Scene == s.scene.Scene {
		s.skipped = true
	}
}
