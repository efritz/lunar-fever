package physics

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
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
			system := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)

			body := newBox(10, 20, 1, 1, 1)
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

func TestPhysicsComponentSystemDampingIsFrameRateIndependent(t *testing.T) {
	w := newWorld()
	system := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)

	fine := newBox(0, 0, 1, 1, 1)
	coarse := newBox(0, 0, 1, 1, 1)
	fine.LinearVelocity = math.Vector{X: 1}
	coarse.LinearVelocity = math.Vector{X: 1}
	w.add(&PhysicsComponent{Body: fine})

	other := newWorld()
	coarseSystem := NewPhysicsComponentSystem(other.eventManager, other.componentManager, other.collection)
	other.add(&PhysicsComponent{Body: coarse})

	for i := 0; i < 10; i++ {
		system.Process(10)
	}
	coarseSystem.Process(100)

	assert.InDelta(t, coarse.LinearVelocity.X, fine.LinearVelocity.X, delta)
	assert.InDelta(t, decay(100), fine.LinearVelocity.X, delta)
}

func TestPhysicsComponentSystemAppliesForcesAndTorque(t *testing.T) {
	w := newWorld()
	system := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)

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

func TestPhysicsComponentSystemSkipsStaticBodies(t *testing.T) {
	w := newWorld()
	system := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)

	recorder := &movedRecorder{}
	NewEntityMovedEventManager(w.eventManager).AddListener(recorder)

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
	system := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)

	recorder := &movedRecorder{}
	NewEntityMovedEventManager(w.eventManager).AddListener(recorder)

	e1 := w.add(&PhysicsComponent{Body: newBox(0, 0, 1, 1, 1)})
	w.add(&PhysicsComponent{Body: newBox(10, 0, 1, 1, 0)})
	e3 := w.add(&PhysicsComponent{Body: newBox(20, 0, 1, 1, 1)})

	system.Process(16)
	assert.Equal(t, []entity.Entity{e1, e3}, recorder.moved)

	w.entityManager.Remove(e1)
	recorder.moved = nil
	system.Process(16)
	assert.Equal(t, []entity.Entity{e3}, recorder.moved)
}

func TestPhysicsAndCollisionSystemsEndToEnd(t *testing.T) {
	w := newWorld()
	movement := NewPhysicsComponentSystem(w.eventManager, w.componentManager, w.collection)
	collision := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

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

	for i := 0; i < 300; i++ {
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

func TestEntityMovedEvent(t *testing.T) {
	e := entity.Entity{ID: 7}
	event := EntityMovedEvent{Entity: e}
	assert.Equal(t, EntityMovedEventType{}, event.EventType())

	recorder := &movedRecorder{}
	event.Notify(recorder)
	assert.Equal(t, []entity.Entity{e}, recorder.moved)
}
