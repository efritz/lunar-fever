package physics

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

func TestIntersects(t *testing.T) {
	for _, tc := range []struct {
		name     string
		b        [4]float32
		expected bool
	}{
		{"overlapping", [4]float32{1, 1, 3, 3}, true},
		{"contained", [4]float32{0.5, 0.5, 1, 1}, true},
		{"containing", [4]float32{-5, -5, 5, 5}, true},
		{"touching edge", [4]float32{2, 0, 4, 2}, true},
		{"touching corner", [4]float32{2, 2, 4, 4}, true},
		{"right", [4]float32{2.1, 0, 4, 2}, false},
		{"left", [4]float32{-3, 0, -0.1, 2}, false},
		{"above", [4]float32{0, -3, 2, -0.1}, false},
		{"below", [4]float32{0, 2.1, 2, 4}, false},
		{"diagonal", [4]float32{3, 3, 4, 4}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, intersects(0, 0, 2, 2, tc.b[0], tc.b[1], tc.b[2], tc.b[3]))
			assert.Equal(t, tc.expected, intersects(tc.b[0], tc.b[1], tc.b[2], tc.b[3], 0, 0, 2, 2))
		})
	}
}

func TestCollisionResolutionSeparatesOverlappingBodies(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: 1, Y: 0}
	body2.LinearVelocity = math.Vector{X: -1, Y: 0}
	w.add(&PhysicsComponent{Body: body1})
	w.add(&PhysicsComponent{Body: body2})

	system.Process(16)

	// Impulses stop the approach and the correction pushes the bodies apart by 80% of
	// the penetration.
	assert.InDelta(t, 0, body1.LinearVelocity.X, 1e-2)
	assert.InDelta(t, 0, body2.LinearVelocity.X, 1e-2)
	assertVectorInDelta(t, math.Vector{X: -0.2, Y: 0}, body1.Position)
	assertVectorInDelta(t, math.Vector{X: 1.7, Y: 0}, body2.Position)
}

func TestCollisionResolutionAgainstStaticWall(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

	body := newBox(0, 0, 1, 1, 1)
	wall := newBox(1.5, 0, 1, 4, 0)
	body.LinearVelocity = math.Vector{X: 1, Y: 0}
	w.add(&PhysicsComponent{Body: body})
	w.add(&PhysicsComponent{Body: wall})

	system.Process(16)

	assert.InDelta(t, 0, body.LinearVelocity.X, 1e-2)
	assertVectorInDelta(t, math.Vector{X: -0.4, Y: 0}, body.Position)
	assert.Equal(t, math.Vector{X: 1.5, Y: 0}, wall.Position)
	assert.Equal(t, math.Vector{}, wall.LinearVelocity)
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
			system := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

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

func TestCollisionResolutionIgnoresRemovedEntities(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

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
	system := NewCollisionResolution(w.eventManager, w.componentManager, w.collection)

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
