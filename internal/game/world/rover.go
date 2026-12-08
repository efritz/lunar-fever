package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// The collider of the rover follows what is drawn of it (client/render): a hull with its
// corners cut off, an axle across each end of it, and a tire on each end of each axle. The
// sizes are measured from the art, in world units from the middle of the rover.
const (
	// roverHalfWidth and roverHalfLength are how far the hull reaches to its sides and to
	// its ends. Its corners are cut from roverNoseHalfWidth out on each end to
	// roverShoulder along each side.
	roverHalfWidth     = float32(68)
	roverHalfLength    = float32(121)
	roverNoseHalfWidth = float32(41)
	roverShoulder      = float32(67)

	// roverAxleOffset is how far ahead of the middle and behind it the axles are, and
	// roverAxleHalfLength how far each reaches to the inside of its tires.
	roverAxleOffset        = float32(60)
	roverAxleHalfLength    = float32(88.5)
	roverAxleHalfThickness = float32(3)

	// A tire is drawn 22 units by 45 with rounded ends, and its collider is a box just
	// inside that. The front tires are drawn turned and collide as if they were straight.
	roverTireHalfWidth  = float32(10)
	roverTireHalfLength = float32(21)

	// roverHalfTrack is how far the outside of the tires is from the middle.
	roverHalfTrack = roverAxleHalfLength + 1 + 2*roverTireHalfWidth
)

// newRoverBody returns the body of the rover, facing up the screen.
func newRoverBody() *physics.Body {
	const (
		density     = 20
		restitution = 0.5
	)

	fixtures := []physics.Fixture{
		physics.NewFixture([]math.Vector{
			{X: -roverNoseHalfWidth, Y: -roverHalfLength},
			{X: +roverNoseHalfWidth, Y: -roverHalfLength},
			{X: +roverHalfWidth, Y: -roverShoulder},
			{X: +roverHalfWidth, Y: +roverShoulder},
			{X: +roverNoseHalfWidth, Y: +roverHalfLength},
			{X: -roverNoseHalfWidth, Y: +roverHalfLength},
			{X: -roverHalfWidth, Y: +roverShoulder},
			{X: -roverHalfWidth, Y: -roverShoulder},
		}, density, restitution, 0, 0),
	}

	// The same at both ends, so that the middle of the body is the middle of the hull
	tireOffset := roverHalfTrack - roverTireHalfWidth
	for _, end := range []float32{-roverAxleOffset, roverAxleOffset} {
		fixtures = append(fixtures,
			physics.NewBasicFixture(0, end, roverAxleHalfLength, roverAxleHalfThickness, density, restitution, 0, 0),
			physics.NewBasicFixture(-tireOffset, end, roverTireHalfWidth, roverTireHalfLength, density, restitution, 0, 0),
			physics.NewBasicFixture(+tireOffset, end, roverTireHalfWidth, roverTireHalfLength, density, restitution, 0, 0),
		)
	}

	return physics.NewBody(constants.BodyRover, fixtures)
}

// RoverTuning is how the rover handles, as a group of the world's Tuning. Speeds are in world
// units per millisecond, and a gain is the fraction of the way a speed moves toward what it is
// steered to, per second. The driving reads them through the world's Tuning on every update,
// so a change is seen by the next.
type RoverTuning struct {
	// Speed and ReverseSpeed are the speeds a rover at full throttle is steered toward, ahead
	// and in reverse. The physics system damps velocity, so it settles below them: at a third
	// of a unit per millisecond ahead, which is half again as fast as a scientist walks.
	Speed        float32
	ReverseSpeed float32

	// MaxSteering is how far the front tires turn to either side, in radians.
	MaxSteering float32

	// ThrottleGain is how fast the rover picks up speed, and BrakeGain how fast it loses it
	// when it is braked or the throttle is against the way it rolls. With no throttle it
	// coasts, and only the damping of the physics system slows it.
	ThrottleGain float32
	BrakeGain    float32

	// Grip is how fast the tires take away the speed of the rover across the way it faces. It
	// is low enough that a rover turned hard at speed slides out before it follows its nose.
	Grip float32

	// SteerRate is how fast the tires turn while the rover is steered, and StraightenRate how
	// fast they come back once it is not, in radians per second.
	SteerRate      float32
	StraightenRate float32

	// CargoSlots is how many crates the rover carries, and LoadReach how near to its hull, in
	// world units, a crate has to lie to be loaded (rover_cargo.go).
	CargoSlots int
	LoadReach  float32
}

// DefaultRoverTuning returns the handling that the rover was tuned to by hand.
func DefaultRoverTuning() RoverTuning {
	return RoverTuning{
		Speed:          1.0,
		ReverseSpeed:   0.45,
		MaxSteering:    0.7,
		ThrottleGain:   1,
		BrakeGain:      6,
		Grip:           4,
		SteerRate:      3.5,
		StraightenRate: 3,
		CargoSlots:     2,
		LoadReach:      40,
	}
}

const (
	// roverWheelbase is the distance between the axles, which is a size of the rover and no
	// tuning. With the tires turned all the way the middle of the rover goes around a circle
	// of about 142 units.
	roverWheelbase = float32(120)

	// roverExitGap is the room left between the side of the rover and a scientist who gets
	// out of it.
	roverExitGap = float32(6)
)

// Driving returns the rover that a scientist is at the wheel of.
func Driving(ctx *World, scientist entity.Entity) (entity.Entity, bool) {
	for _, rover := range ctx.RoverCollection.Entities() {
		if roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover); ok && roverComponent.Driven && roverComponent.Driver == scientist {
			return rover, true
		}
	}

	return entity.Entity{}, false
}

// EnterRover puts a scientist who is up at the wheel of a rover that nobody is driving.
// The scientist rides in the rover from then on: their body is carried with it and
// collides with nothing. It returns false, and does nothing, otherwise.
func EnterRover(ctx *World, scientist, rover entity.Entity) bool {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok || roverComponent.Driven {
		return false
	}

	roverPhysicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok || ctx.Fallen(scientist) {
		return false
	}

	roverComponent.Driver = scientist
	roverComponent.Driven = true
	physicsComponent.CollisionsDisabled = true
	carry(physicsComponent.Body, roverPhysicsComponent.Body)

	return true
}

// ExitRover stands the driver of a rover beside it and leaves the rover to brake. It
// returns false, and does nothing, if nobody is driving the rover, if it is still rolling,
// or if there is no room to stand on any side of it.
func ExitRover(ctx *World, rover entity.Entity) bool {
	spot, ok := exitSpot(ctx, rover)
	if !ok {
		return false
	}

	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(roverComponent.Driver)
	if !ok {
		return false
	}

	roverComponent.Driven = false
	physicsComponent.CollisionsDisabled = false
	physicsComponent.Body.Position = spot

	return true
}

// roverSides are the sides of the rover as the way out of it in its own frame, in the order
// that a scientist or a crate is set down in, and how far its collider reaches that way.
var roverSides = []struct {
	out   math.Vector
	reach float32
}{
	{math.Vector{X: -1}, roverHalfWidth},
	{math.Vector{X: 1}, roverHalfWidth},
	{math.Vector{Y: 1}, roverHalfLength},
	{math.Vector{Y: -1}, roverHalfLength},
}

// exitSpot returns where the driver of a rover would stand if they got out of it now: the
// first of its left, its right, its back, and its front that nothing is in the way of. The
// flag is false if nobody is driving it, if it is rolling, or if every side is taken.
func exitSpot(ctx *World, rover entity.Entity) (math.Vector, bool) {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	if !ok || !roverComponent.Driven {
		return math.Vector{}, false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return math.Vector{}, false
	}
	body := physicsComponent.Body

	if body.LinearVelocity.Len() >= StandingSpeed {
		return math.Vector{}, false
	}

	for _, side := range roverSides {
		out := body.Rotation.Mul(side.out)
		along := out.Orthogonalize().Muls(constants.AgentRadius)
		spot := body.Position.Add(out.Muls(side.reach + roverExitGap + constants.AgentRadius))

		// Everything from the side of the rover to the far side of where the scientist
		// would stand has to be clear, so that they are not stood beyond a wall
		near := body.Position.Add(out.Muls(side.reach))
		far := spot.Add(out.Muls(constants.AgentRadius))
		area := math.BoundsOf(near.Add(along), near.Sub(along), far.Add(along), far.Sub(along))

		if clear(ctx, area, rover, roverComponent.Driver) {
			return spot, true
		}
	}

	return math.Vector{}, false
}

// clear returns true if no body that collides is in an area, apart from the two given.
func clear(ctx *World, area math.Rect, rover, driver entity.Entity) bool {
	free := true
	ctx.BodyIndex.Query(area, func(other entity.Entity, bounds math.Rect) bool {
		if other == rover || other == driver {
			return true
		}

		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(other); ok && !physicsComponent.CollisionsDisabled {
			free = false
		}

		return free
	})

	return free
}

// carry puts the body of a driver where the rover is, facing the way it faces.
func carry(driver, rover *physics.Body) {
	driver.Position = rover.Position
	driver.LinearVelocity = math.Vector{}
	driver.AngularVelocity = 0
	driver.SetOrient(rover.Orient)
}

// driveRover turns what is asked of a rover into its velocity and the way it faces, over a
// length of time.
//
// The rover is steered like a car. Its tires turn toward where they are steered, and it
// turns only as it rolls: by the angle of its tires over the distance between its axles for
// every unit it goes ahead, and the other way in reverse. Its speed ahead moves toward what
// the throttle asks, and its speed sideways is taken away by the grip of the tires, slowly
// enough that it slides out of a hard turn.
//
// Speeds move toward what they are steered to by the time that has passed and not by the
// update, so the rover handles the same however fast the game is updated.
func driveRover(body *physics.Body, roverComponent *RoverComponent, tuning *RoverTuning, elapsedMs int64) {
	dt := float32(elapsedMs) / 1000

	if roverComponent.Steer != 0 {
		turned := roverComponent.Steering + math.Clamp(roverComponent.Steer, -1, 1)*tuning.SteerRate*dt
		roverComponent.Steering = math.Clamp(turned, -tuning.MaxSteering, tuning.MaxSteering)
	} else if roverComponent.Steering > 0 {
		// The tires stop at straight: a step past it would leave them turning back and forth
		roverComponent.Steering = max(0, roverComponent.Steering-tuning.StraightenRate*dt)
	} else {
		roverComponent.Steering = min(0, roverComponent.Steering+tuning.StraightenRate*dt)
	}

	// A sprite faces up at no rotation, so ahead is up the screen
	rolled := body.LinearVelocity.Dot(body.Rotation.Mul(math.Vector{Y: -1})) * float32(elapsedMs)
	body.SetOrient(body.Orient + rolled*float32(stdmath.Tan(float64(roverComponent.Steering)))/roverWheelbase)

	// The velocity is left pointing where it did, so what was ahead of a rover that has
	// turned is now partly across it
	ahead := body.Rotation.Mul(math.Vector{Y: -1})
	right := body.Rotation.Mul(math.Vector{X: 1})
	along := body.LinearVelocity.Dot(ahead)
	across := body.LinearVelocity.Dot(right)

	throttle := math.Clamp(roverComponent.Throttle, -1, 1)
	switch {
	case roverComponent.Brake:
		along = approach(along, 0, tuning.BrakeGain, dt)
	case throttle > 0:
		along = approach(along, throttle*tuning.Speed, tuning.againstGain(along < 0), dt)
	case throttle < 0:
		along = approach(along, throttle*tuning.ReverseSpeed, tuning.againstGain(along > 0), dt)
	}
	across = approach(across, 0, tuning.Grip, dt)

	body.LinearVelocity = ahead.Muls(along).Add(right.Muls(across))
}

// againstGain returns the gain of a throttle: that of the brake if it is against the way
// the rover rolls, and that of the engine if it is with it.
func (t *RoverTuning) againstGain(against bool) float32 {
	if against {
		return t.BrakeGain
	}

	return t.ThrottleGain
}

// approach moves a value toward a target with a gain over dt seconds. It never passes the
// target, however long dt is.
func approach(value, target, gain, dt float32) float32 {
	return target + (value-target)*float32(stdmath.Exp(float64(-gain*dt)))
}
