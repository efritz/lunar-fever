package physics

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

func TestCollisionResolutionSeparatesOverlappingBodies(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: 1, Y: 0}
	body2.LinearVelocity = math.Vector{X: -1, Y: 0}
	w.add(&PhysicsComponent{Body: body1})
	w.add(&PhysicsComponent{Body: body2})

	system.Process(8)

	// Impulses stop the approach and the correction pushes the bodies apart by 80% of
	// the penetration, which is what 8 ms removes.
	assert.InDelta(t, 0, body1.LinearVelocity.X, 1e-2)
	assert.InDelta(t, 0, body2.LinearVelocity.X, 1e-2)
	assertVectorInDelta(t, math.Vector{X: -0.2, Y: 0}, body1.Position)
	assertVectorInDelta(t, math.Vector{X: 1.7, Y: 0}, body2.Position)
}

func TestCollisionResolutionAgainstStaticWall(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body := newBox(0, 0, 1, 1, 1)
	wall := newBox(1.5, 0, 1, 4, 0)
	body.LinearVelocity = math.Vector{X: 1, Y: 0}
	w.add(&PhysicsComponent{Body: body})
	w.add(&PhysicsComponent{Body: wall})

	system.Process(8)

	assert.InDelta(t, 0, body.LinearVelocity.X, 1e-2)
	assertVectorInDelta(t, math.Vector{X: -0.4, Y: 0}, body.Position)
	assert.Equal(t, math.Vector{X: 1.5, Y: 0}, wall.Position)
	assert.Equal(t, math.Vector{}, wall.LinearVelocity)
}

// TestCollisionResolutionSeparatesByTimeAndNotByUpdates checks that two bodies at rest that
// overlap by half a unit are left as deep in one another after 16 ms however many updates
// the time was cut into.
func TestCollisionResolutionSeparatesByTimeAndNotByUpdates(t *testing.T) {
	const totalMs = 16

	for _, tc := range []struct {
		name   string
		stepMs int64
	}{
		{name: "steps of 1 ms", stepMs: 1},
		{name: "steps of 2 ms", stepMs: 2},
		{name: "steps of 4 ms", stepMs: 4},
		{name: "steps of 8 ms", stepMs: 8},
		{name: "one step of 16 ms", stepMs: 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

			body1 := newBox(0, 0, 1, 1, 1)
			body2 := newBox(1.5, 0, 1, 1, 1)
			w.add(&PhysicsComponent{Body: body1})
			w.add(&PhysicsComponent{Body: body2})

			for elapsedMs := int64(0); elapsedMs < totalMs; elapsedMs += tc.stepMs {
				system.Process(tc.stepMs)
			}

			// Four fifths of the overlap go in each 8 ms, which leaves a twenty-fifth of it.
			overlap := 2 - (body2.Position.X - body1.Position.X)
			assert.InDelta(t, 0.02, overlap, delta)
		})
	}
}

// TestCollisionResolutionOfALongUpdateStopsWhereBodiesTouch checks that an update of a
// whole second, which removes all of an overlap, does not push the bodies past one another.
func TestCollisionResolutionOfALongUpdateStopsWhereBodiesTouch(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	w.add(&PhysicsComponent{Body: body1})
	w.add(&PhysicsComponent{Body: body2})

	system.Process(1000)

	assertVectorInDelta(t, math.Vector{X: -0.25, Y: 0}, body1.Position)
	assertVectorInDelta(t, math.Vector{X: 1.75, Y: 0}, body2.Position)
}

// TestCollisionResolutionOfNoTimeMovesNothing checks that an update of no time, which the
// game makes while a menu holds the world still, leaves overlapping bodies where they are.
func TestCollisionResolutionOfNoTimeMovesNothing(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	w.add(&PhysicsComponent{Body: body1})
	w.add(&PhysicsComponent{Body: body2})

	system.Process(0)

	assert.Equal(t, math.Vector{}, body1.Position)
	assert.Equal(t, math.Vector{X: 1.5}, body2.Position)
}

func TestCollisionResolutionSkips(t *testing.T) {
	for _, tc := range []struct {
		name               string
		density1, density2 float32
		x2                 float32
		disabled1          bool
		disabled2          bool
	}{
		{name: "separated", density1: 1, density2: 1, x2: 3},
		{name: "touching", density1: 1, density2: 1, x2: 2},
		{name: "both static", density1: 0, density2: 0, x2: 1.5},
		{name: "first has collisions disabled", density1: 1, density2: 1, x2: 1.5, disabled1: true},
		{name: "second has collisions disabled", density1: 1, density2: 1, x2: 1.5, disabled2: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

			body1 := newBox(0, 0, 1, 1, tc.density1)
			body2 := newBox(tc.x2, 0, 1, 1, tc.density2)
			body1.LinearVelocity = math.Vector{X: 1, Y: 0}
			body2.LinearVelocity = math.Vector{X: -1, Y: 0}
			w.add(&PhysicsComponent{Body: body1, CollisionsDisabled: tc.disabled1})
			w.add(&PhysicsComponent{Body: body2, CollisionsDisabled: tc.disabled2})

			system.Process(16)

			assert.Equal(t, math.Vector{}, body1.Position)
			assert.Equal(t, math.Vector{X: tc.x2}, body2.Position)
			assert.Equal(t, math.Vector{X: 1}, body1.LinearVelocity)
			assert.Equal(t, math.Vector{X: -1}, body2.LinearVelocity)
		})
	}
}

type collisionRecorder struct {
	collisions []EntitiesCollidedEvent
}

func (r *collisionRecorder) onEntitiesCollided(e EntitiesCollidedEvent) {
	r.collisions = append(r.collisions, e)
}

func TestCollisionResolutionAnnouncesBodiesThatMeet(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	recorder := &collisionRecorder{}
	w.collided.Subscribe(recorder.onEntitiesCollided)

	// The body made second is to the left, so the normal from the first to the second
	// points left. A third body touches neither.
	body1 := newBox(1.5, 0, 1, 1, 1)
	body2 := newBox(0, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: -1, Y: 0.5}
	body2.LinearVelocity = math.Vector{X: 2, Y: 0}
	e1 := w.add(&PhysicsComponent{Body: body1})
	e2 := w.add(&PhysicsComponent{Body: body2})
	w.add(&PhysicsComponent{Body: newBox(8, 8, 1, 1, 1)})

	system.Process(16)

	if assert.Len(t, recorder.collisions, 1) {
		collision := recorder.collisions[0]
		assert.Equal(t, e1, collision.Entity1)
		assert.Equal(t, e2, collision.Entity2)
		assertVectorInDelta(t, math.Vector{X: -1, Y: 0}, collision.Normal)
		assert.Equal(t, math.Vector{X: -1, Y: 0.5}, collision.Velocity1, "the velocity it met with, not the one it was left with")
		assert.Equal(t, math.Vector{X: 2, Y: 0}, collision.Velocity2)
		assert.InDelta(t, 3, collision.ClosingSpeed(), 1e-6)
	}
	assert.NotEqual(t, math.Vector{X: -1, Y: 0.5}, body1.LinearVelocity, "the bodies were pushed apart before it was announced")

	// Bodies that still overlap are announced again on the next step, now closing no more
	system.Process(16)
	if assert.Len(t, recorder.collisions, 2) {
		assert.LessOrEqual(t, recorder.collisions[1].ClosingSpeed(), float32(1e-2))
	}
}

func TestCollisionResolutionIgnoresRemovedEntities(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	w.add(&PhysicsComponent{Body: body1})
	e2 := w.add(&PhysicsComponent{Body: body2})
	w.entityManager.Remove(e2)

	system.Process(16)

	assert.Equal(t, math.Vector{}, body1.Position)
	assert.Equal(t, math.Vector{X: 1.5}, body2.Position)
}

func TestCollisionResolutionManyBodies(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	// A row of three overlapping boxes between two static walls. Each pair is resolved,
	// and the middle box, pushed equally from both sides, stays put.
	left := newBox(-3.5, 0, 1, 4, 0)
	a := newBox(-1.9, 0, 1, 1, 1)
	b := newBox(0, 0, 1, 1, 1)
	c := newBox(1.9, 0, 1, 1, 1)
	right := newBox(3.5, 0, 1, 4, 0)
	for _, body := range []*Body{left, a, b, c, right} {
		w.add(&PhysicsComponent{Body: body})
	}

	system.Process(16)

	assert.Equal(t, math.Vector{X: -3.5}, left.Position)
	assert.Equal(t, math.Vector{X: 3.5}, right.Position)
	assert.InDelta(t, 0, b.Position.X, delta)
	assert.InDelta(t, -a.Position.X, c.Position.X, delta)
	assert.InDelta(t, 0, a.Position.Y, delta)
	assert.InDelta(t, 0, c.Position.Y, delta)
}
