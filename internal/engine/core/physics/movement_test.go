package physics

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decay(elapsedMs int64) float32 {
	return float32(stdmath.Exp(-float64(LinearDamping) * float64(elapsedMs) / 1000))
}

func TestPhysicsComponentSystemIntegratesAndDamps(t *testing.T) {
	for _, tc := range []struct {
		name      string
		elapsedMs int64
		velocity  math.Vector
	}{
		{"one frame", 16, math.Vector{X: 0.1, Y: -0.05}},
		{"long frame", 100, math.Vector{X: -0.2, Y: 0.3}},
		{"zero elapsed", 0, math.Vector{X: 0.1, Y: 0.1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

			// The box is large enough that none of these steps is longer than it may be
			body := newBox(10, 20, 40, 40, 1)
			body.LinearVelocity = tc.velocity
			w.add(&PhysicsComponent{Body: body})

			system.Process(tc.elapsedMs)

			// Position advances by the undamped velocity, then the velocity decays.
			dt := float32(tc.elapsedMs)
			assertVectorInDelta(t, math.Vector{X: 10, Y: 20}.Add(tc.velocity.Muls(dt)), body.Position)
			assertVectorInDelta(t, tc.velocity.Muls(decay(tc.elapsedMs)), body.LinearVelocity)
		})
	}
}

// A body is moved no further in a step than half its narrower side, so that it cannot pass
// through a body thinner than it is fast. It keeps the velocity it had.
func TestPhysicsComponentSystemLimitsAStepToHalfTheBody(t *testing.T) {
	for _, tc := range []struct {
		name      string
		elapsedMs int64
		velocity  math.Vector
		moved     math.Vector
	}{
		{"a step within the limit is whole", 4, math.Vector{X: 0.5}, math.Vector{X: 2}},
		{"a fast body goes half its width", 8, math.Vector{X: 5}, math.Vector{X: 3}},
		{"so does a slow one on a long update", 100, math.Vector{Y: -0.5}, math.Vector{Y: -3}},
		{"along the way it was going", 10, math.Vector{X: 3, Y: 4}, math.Vector{X: 1.8, Y: 2.4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

			// Six wide and ten tall
			body := newBox(0, 0, 3, 5, 1)
			body.LinearVelocity = tc.velocity
			w.add(&PhysicsComponent{Body: body})

			system.Process(tc.elapsedMs)

			assertVectorInDelta(t, tc.moved, body.Position)
			assertVectorInDelta(t, tc.velocity.Muls(decay(tc.elapsedMs)), body.LinearVelocity)
		})
	}
}

// A fast body that is stepped into a thin wall is found against the near side of it, and
// pushed back out the way it came, where without the limit it would have gone through.
func TestAFastBodyDoesNotPassThroughAThinWall(t *testing.T) {
	w := newWorld()
	movement := NewMovementSystem(w.componentManager, w.collection, &w.moved)
	collision := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	// A wall four thick, and a box sixteen wide that would cover sixty in a step
	wall := newBox(0, 0, 2, 40, 0)
	box := newBox(-14, 0, 8, 8, 0.3)
	box.LinearVelocity = math.Vector{X: 7.5}
	w.add(&PhysicsComponent{Body: wall})
	w.add(&PhysicsComponent{Body: box})

	for range 50 {
		movement.Process(8)
		collision.Process(8)
		require.Less(t, box.Position.X, float32(0), "the middle of the box never passes the middle of the wall")
	}
}

func TestPhysicsComponentSystemDampingIsFrameRateIndependent(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	fine := newBox(0, 0, 1, 1, 1)
	coarse := newBox(0, 0, 1, 1, 1)
	fine.LinearVelocity = math.Vector{X: 1}
	coarse.LinearVelocity = math.Vector{X: 1}
	w.add(&PhysicsComponent{Body: fine})

	other := newWorld()
	coarseSystem := NewMovementSystem(other.componentManager, other.collection, &other.moved)
	other.add(&PhysicsComponent{Body: coarse})

	for range 10 {
		system.Process(10)
	}
	coarseSystem.Process(100)

	assert.InDelta(t, coarse.LinearVelocity.X, fine.LinearVelocity.X, delta)
	assert.InDelta(t, decay(100), fine.LinearVelocity.X, delta)
}

func TestPhysicsComponentSystemAppliesForcesAndTorque(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	// Mass 4, inertia 8/3.
	body := newBox(0, 0, 1, 1, 1)
	body.ApplyForce(math.Vector{X: 0.04, Y: 0})
	body.ApplyTorque(0.008 / 3)
	w.add(&PhysicsComponent{Body: body})

	system.Process(10)

	// v = F/m * dt = 0.1, x = v * dt = 1, w = T/I * dt = 0.01, orient = w * dt = 0.1.
	assert.InDelta(t, 1, body.Position.X, delta)
	assert.InDelta(t, 0.1, body.Orient, delta)
	assert.InDelta(t, 0.1*decay(10), body.LinearVelocity.X, delta)
	assert.InDelta(t, 0.01*decay(10), body.AngularVelocity, delta)
	assertVectorInDelta(t, math.Vector{X: math.Cos32(0.1), Y: math.Sin32(0.1)}, body.Rotation.Mul(math.Vector{X: 1}))

	// Forces are cleared after each step.
	assert.Equal(t, math.Vector{}, body.force)
	assert.Zero(t, body.torque)

	system.Process(10)
	assert.Less(t, body.LinearVelocity.X, 0.1*decay(10))
}

// A force beside the middle of a body is turned into both of its velocities by the step.
func TestPhysicsComponentSystemTurnsABodyPushedOffItsMiddle(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	body := newBox(0, 0, 1, 1, 1)
	w.add(&PhysicsComponent{Body: body})

	body.ApplyForceAt(math.Vector{Y: 0.04}, math.Vector{X: 1})
	system.Process(10)

	assert.Greater(t, body.LinearVelocity.Y, float32(0))
	assert.Zero(t, body.LinearVelocity.X)
	assert.Greater(t, body.AngularVelocity, float32(0), "clockwise on screen, with y pointing down")
	assert.Greater(t, body.Orient, float32(0))
	assert.Zero(t, body.torque, "the turn is spent with the force")
}

func TestPhysicsComponentSystemSkipsStaticBodies(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	recorder := &movedRecorder{}
	w.moved.Subscribe(recorder.onEntityMoved)

	wall := newBox(5, 5, 1, 1, 0)
	wall.LinearVelocity = math.Vector{X: 1}
	w.add(&PhysicsComponent{Body: wall})

	system.Process(16)

	assert.Equal(t, math.Vector{X: 5, Y: 5}, wall.Position)
	assert.Equal(t, math.Vector{X: 1}, wall.LinearVelocity)
	assert.Empty(t, recorder.moved)
}

func TestPhysicsComponentSystemDispatchesEntityMoved(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	recorder := &movedRecorder{}
	w.moved.Subscribe(recorder.onEntityMoved)

	moving := newBox(0, 0, 1, 1, 1)
	moving.LinearVelocity = math.Vector{X: 0.05}
	turning := newBox(20, 0, 1, 1, 1)
	turning.AngularVelocity = 0.01
	pushed := newBox(40, 0, 1, 1, 1)
	pushed.ApplyForce(math.Vector{Y: 1})

	e1 := w.add(&PhysicsComponent{Body: moving})
	w.add(&PhysicsComponent{Body: newBox(10, 0, 1, 1, 0)})
	e3 := w.add(&PhysicsComponent{Body: turning})
	e4 := w.add(&PhysicsComponent{Body: pushed})

	system.Process(16)
	assert.Equal(t, []entity.Entity{e1, e3, e4}, recorder.moved)

	w.entityManager.Remove(e1)
	recorder.moved = nil
	system.Process(16)
	assert.Equal(t, []entity.Entity{e3, e4}, recorder.moved)
}

// A body at rest is stepped like any other and ends where it began, which is not a move.
func TestPhysicsComponentSystemDoesNotAnnounceABodyAtRest(t *testing.T) {
	w := newWorld()
	system := NewMovementSystem(w.componentManager, w.collection, &w.moved)

	recorder := &movedRecorder{}
	w.moved.Subscribe(recorder.onEntityMoved)

	resting := newBox(3, 4, 1, 1, 1)
	w.add(&PhysicsComponent{Body: resting})

	system.Process(16)

	assert.Equal(t, math.Vector{X: 3, Y: 4}, resting.Position)
	assert.Empty(t, recorder.moved)

	// It is announced on the step that moves it.
	resting.LinearVelocity = math.Vector{X: 0.05}
	system.Process(16)
	assert.Len(t, recorder.moved, 1)
}

func TestPhysicsAndCollisionSystemsEndToEnd(t *testing.T) {
	w := newWorld()
	movement := NewMovementSystem(w.componentManager, w.collection, &w.moved)
	collision := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	// Two boxes slide toward each other along x until they meet, and a third box drifts
	// into a static wall.
	body1 := newBox(-10, 0, 1, 1, 1)
	body2 := newBox(10, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: 0.05}
	body2.LinearVelocity = math.Vector{X: -0.05}

	body3 := newBox(0, 20, 1, 1, 1)
	wall := newBox(0, 30, 8, 1, 0)
	body3.LinearVelocity = math.Vector{Y: 0.05}

	for _, body := range []*Body{body1, body2, body3, wall} {
		w.add(&PhysicsComponent{Body: body})
	}

	for i := range 300 {
		movement.Process(16)
		collision.Process(16)

		gap := body2.Position.X - body1.Position.X
		require.Greater(t, gap, float32(1.5), "boxes tunneled into each other at step %d", i)
		require.Less(t, body3.Position.Y, float32(29), "box passed into the wall at step %d", i)
	}

	// The pair met symmetrically and stopped, separated by roughly their combined width.
	assert.InDelta(t, 0, body1.Position.X+body2.Position.X, 1e-2)
	assert.InDelta(t, 2, body2.Position.X-body1.Position.X, 0.1)
	assert.InDelta(t, 0, body1.Position.Y, delta)
	assert.InDelta(t, 0, body1.LinearVelocity.X, 1e-3)

	// The drifting box came to rest against the wall, which did not move.
	assert.InDelta(t, 28, body3.Position.Y, 0.1)
	assert.Equal(t, math.Vector{Y: 30}, wall.Position)
}
