package physics

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

type Body struct {
	Name            string
	Fixtures        []Fixture
	inverseMass     float32
	inverseInertia  float32
	Position        math.Vector
	LinearVelocity  math.Vector
	AngularVelocity float32
	Orient          float32
	Rotation        math.Matrix32
	force           math.Vector
	torque          float32

	// maxStep is the furthest the body is moved in one step: half of its narrower side.
	// A body that went further could pass the middle of a thin body it had not yet
	// touched, and be pushed out of the far side of it.
	maxStep float32
}

// NewBody returns a body made of the given fixtures, which become its own: their vertices
// are moved to be about the centroid of the body, and each is told which body it is part
// of. A fixture is given to one body.
func NewBody(name string, fixtures []Fixture) *Body {
	mass := float32(0)
	inertia := float32(0)
	centroid := math.Vector{}

	for _, fixture := range fixtures {
		fixtureCentroid := math.Vector{}
		fixtureArea := float32(0)
		fixtureInertia := float32(0)

		for i, p1 := range fixture.Vertices {
			p2 := fixture.Vertices[(i+1)%len(fixture.Vertices)]

			triangleArea := p1.X*p2.Y - p2.X*p1.Y

			fixtureArea += triangleArea
			fixtureCentroid = fixtureCentroid.Add(p1.Muls(triangleArea / 6))
			fixtureCentroid = fixtureCentroid.Add(p2.Muls(triangleArea / 6))

			x2 := p1.X*p1.X + p1.X*p2.X + p2.X*p2.X
			y2 := p1.Y*p1.Y + p1.Y*p2.Y + p2.Y*p2.Y
			fixtureInertia += (x2 + y2) * triangleArea
		}

		fixtureArea /= 2
		fixtureInertia /= 12

		fixtureCentroid = fixtureCentroid.Divs(fixtureArea)

		fixtureMass := fixtureArea * fixture.density
		fixtureInertia = fixtureInertia * fixture.density

		centroid = centroid.Add(fixtureCentroid.Muls(fixtureMass))

		mass += fixtureMass
		inertia += fixtureInertia
	}

	if mass != 0 {
		centroid = centroid.Divs(mass)

		// The inertia above is about the body's local origin. Move it to the centroid, which
		// the vertices are re-centered on below and which the body rotates about.
		inertia -= mass * centroid.Dot(centroid)
	}

	inverseMass := float32(0)
	if mass != 0 {
		inverseMass = 1 / mass
	}

	inverseInertia := float32(0)
	if inertia != 0 {
		inverseInertia = 1 / inertia
	}

	for _, fixture := range fixtures {
		for i, v := range fixture.Vertices {
			fixture.Vertices[i] = v.Sub(centroid)
		}
	}

	body := &Body{
		Name:           name,
		Fixtures:       fixtures,
		inverseMass:    inverseMass,
		inverseInertia: inverseInertia,
		Rotation:       math.Matrix32{1, 0, 0, 1},
	}

	// A fixture is copied wherever it is handed on, and every copy knows its body.
	for i := range fixtures {
		fixtures[i].body = body
	}

	if len(fixtures) > 0 {
		bounds := body.NonorientedBound()
		body.maxStep = min(bounds.Width(), bounds.Height()) / 2
	}

	return body
}

// SetOrient turns the body to an angle in radians and keeps its rotation matrix in step,
// which setting Orient alone does not.
func (b *Body) SetOrient(radians float32) {
	c := math.Cos32(radians)
	s := math.Sin32(radians)

	b.Orient = radians
	b.Rotation = math.Matrix32{c, -s, s, c}
}

// Static returns true if nothing moves the body: it has no mass, as a wall has none.
func (b *Body) Static() bool {
	return b.inverseMass == 0
}

// ApplyForce pushes the body at its middle, which moves it and does not turn it. The force
// is added to what the next step of the movement system turns into velocity, and holds for
// the whole of that step, so a push that lasts is applied again on every update.
//
// A static body takes no force: nothing moves it, and so nothing would clear what it was
// given.
func (b *Body) ApplyForce(force math.Vector) {
	if b.Static() {
		return
	}

	b.force = b.force.Add(force)
}

// ApplyForceAt pushes the body at a point in the world, which need not be on the body. It
// moves the body as the same force at its middle would, and turns it by how far to the
// side of the middle the force passes. With y pointing down, a force down the screen at
// a point to the right of the middle turns the body clockwise on screen.
func (b *Body) ApplyForceAt(force, point math.Vector) {
	b.ApplyForce(force)
	b.ApplyTorque(point.Sub(b.Position).Cross(force))
}

// ApplyTorque turns the body without moving it, by what the next step of the movement
// system turns into angular velocity. A static body takes none.
func (b *Body) ApplyTorque(torque float32) {
	if b.Static() {
		return
	}

	b.torque += torque
}

func (b *Body) ClearForces() {
	b.force = math.Vector{}
	b.torque = 0
}

func (b *Body) ApplyImpulse(impulse math.Vector, contact math.Vector, negative bool) {
	if negative {
		impulse = impulse.Neg()
	}

	b.LinearVelocity = b.LinearVelocity.Add(impulse.Muls(b.inverseMass))
	b.AngularVelocity += b.inverseInertia * contact.Cross(impulse)
}

// NonorientedBound returns the bounds of the body where it is, as if it had not been turned.
// Something drawn over these bounds and turned by the body's orientation covers the body.
func (b *Body) NonorientedBound() math.Rect {
	return b.bound(false)
}

// CoverBound returns the bounds of the body as it lies in the world, turned as it is.
func (b *Body) CoverBound() math.Rect {
	return b.bound(true)
}

func (b *Body) bound(oriented bool) math.Rect {
	bounds := math.BoundsOf()
	for _, fixture := range b.Fixtures {
		for i, vertex := range fixture.Vertices {
			if oriented {
				bounds = bounds.Including(fixture.VertexInWorldSpace(i))
			} else {
				bounds = bounds.Including(vertex.Add(b.Position))
			}
		}
	}

	return bounds
}
