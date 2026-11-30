package physics

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
)

type Contact struct {
	fixture1        Fixture
	body1           *Body
	fixture2        Fixture
	body2           *Body
	contacts        []math.Vector
	bounces         []float32
	penetration     float32
	normal          math.Vector
	restitution     float32
	staticFriction  float32
	dynamicFriction float32
}

type penetrationQueryResult struct {
	index    int
	distance float32
}

// TODO - attach body to fixtures

func NewContact(fixture1 Fixture, body1 *Body, fixture2 Fixture, body2 *Body) *Contact {
	penetration1 := queryFaceDirections(fixture1, body1, fixture2, body2)
	if penetration1.distance >= 0 {
		return nil
	}

	penetration2 := queryFaceDirections(fixture2, body2, fixture1, body1)
	if penetration2.distance >= 0 {
		return nil
	}

	if greaterThan(penetration1.distance, penetration2.distance) {
		return newContact(fixture1, body1, fixture2, body2, penetration1.index, false)
	} else {
		return newContact(fixture2, body2, fixture1, body1, penetration2.index, true)
	}
}

func greaterThan(a, b float32) bool {
	const (
		biasRelative = 0.95
		biasAbsolute = 0.01
	)

	// TODO - .... why?
	return a >= b*biasRelative+a*biasAbsolute
}

func newContact(ref Fixture, refBody *Body, inc Fixture, incBody *Body, refIndex int, flipped bool) *Contact {
	incIndex := findIncidentFace(inc, incBody, ref.NormalInWorldSpace(refBody, refIndex))

	refv1 := ref.VertexInWorldSpace(refBody, refIndex)
	refv2 := ref.VertexInWorldSpace(refBody, (refIndex+1)%len(ref.Vertices))

	incv1 := inc.VertexInWorldSpace(incBody, incIndex)
	incv2 := inc.VertexInWorldSpace(incBody, (incIndex+1)%len(inc.Vertices))

	refFaceNormal := ref.NormalInWorldSpace(refBody, refIndex)
	sideNormal1 := refFaceNormal.Orthogonalize()
	sideNormal2 := refFaceNormal.Orthogonalize().Neg()

	incv1, incv2, clip1 := clip(sideNormal2, refv1, incv1, incv2)
	incv1, incv2, clip2 := clip(sideNormal1, refv2, incv1, incv2)

	if !clip1 || !clip2 {
		return nil
	}

	penetration := float32(0)
	var contacts []math.Vector

	d1 := refFaceNormal.Dot(incv1) - refFaceNormal.Dot(refv1)
	d2 := refFaceNormal.Dot(incv2) - refFaceNormal.Dot(refv2)

	if d1 <= 0 {
		penetration += -d1
		contacts = append(contacts, incv1)
	}

	if d2 <= 0 {
		penetration += -d2
		contacts = append(contacts, incv2)
	}

	if len(contacts) == 0 {
		return nil
	}

	var c *Contact
	if !flipped {
		c = &Contact{
			fixture1:        ref,
			body1:           refBody,
			fixture2:        inc,
			body2:           incBody,
			contacts:        contacts,
			penetration:     penetration / float32(len(contacts)),
			normal:          refFaceNormal,
			restitution:     max(inc.restitution, ref.restitution),
			staticFriction:  math.Sqrt32(inc.staticFriction * ref.staticFriction),
			dynamicFriction: math.Sqrt32(inc.dynamicFriction * ref.dynamicFriction),
		}
	} else {
		c = &Contact{
			fixture1:        inc,
			body1:           incBody,
			fixture2:        ref,
			body2:           refBody,
			contacts:        contacts,
			penetration:     penetration / float32(len(contacts)),
			normal:          refFaceNormal.Neg(),
			restitution:     max(inc.restitution, ref.restitution),
			staticFriction:  math.Sqrt32(inc.staticFriction * ref.staticFriction),
			dynamicFriction: math.Sqrt32(inc.dynamicFriction * ref.dynamicFriction),
		}
	}

	// The speed at which each contact point should separate is fixed by how fast the bodies
	// approach before any impulses are applied. Deriving it from the velocity during the solver
	// iterations would scale the bounce down with every pass.
	c.bounces = make([]float32, len(c.contacts))
	for i, contact := range c.contacts {
		r1 := contact.Sub(c.body1.Position)
		r2 := contact.Sub(c.body2.Position)

		if vn := getRelativeVelocity(c.body1, c.body2, r1, r2).Dot(c.normal); vn < 0 {
			c.bounces[i] = -vn * c.restitution
		}
	}

	return c
}

func queryFaceDirections(fixture1 Fixture, body1 *Body, fixture2 Fixture, body2 *Body) penetrationQueryResult {
	bestIndex := 0
	bestDistance := float32(-stdmath.MaxFloat32)

	for i := range fixture1.Vertices {
		face := fixture1.NormalInWorldSpace(body1, i)
		support := fixture2.VertexInWorldSpace(body2, getSupportPoint(fixture2, body2, face.Neg()))
		distance := face.Dot(support) - face.Dot(fixture1.VertexInWorldSpace(body1, i))

		if distance > bestDistance {
			bestIndex = i
			bestDistance = distance
		}
	}

	return penetrationQueryResult{
		index:    bestIndex,
		distance: bestDistance,
	}
}

func getSupportPoint(fixture Fixture, body *Body, direction math.Vector) int {
	bestIndex := 0
	bestDistance := float32(-stdmath.MaxFloat32)

	for i := range fixture.Vertices {
		distance := fixture.VertexInWorldSpace(body, i).Dot(direction)

		if distance > bestDistance {
			bestIndex = i
			bestDistance = distance
		}
	}

	return bestIndex
}

func findIncidentFace(fixture Fixture, body *Body, normal math.Vector) int {
	bestIndex := 0
	bestDistance := float32(stdmath.MaxFloat32)

	for i := range fixture.Vertices {
		distance := normal.Dot(fixture.NormalInWorldSpace(body, i))

		if distance < bestDistance {
			bestIndex = i
			bestDistance = distance
		}
	}

	return bestIndex
}

func clip(normal, point, v1, v2 math.Vector) (newV1, newV2 math.Vector, _ bool) {
	d1 := normal.Dot(v1) - normal.Dot(point)
	d2 := normal.Dot(v2) - normal.Dot(point)

	if d1 < 0 && d2 < 0 {
		return v1, v2, false
	}
	if d1 >= 0 && d2 >= 0 {
		return v1, v2, true
	}

	if d2 >= 0 {
		v1, v2 = v2, v1
		d1, d2 = d2, d1
	}

	v2 = v2.Sub(v1).Muls(d1 / (d1 - d2)).Add(v1)
	return v1, v2, true
}

//
//

const (
	// penetrationAllowance is how deep two bodies may rest in one another without being
	// pushed apart.
	penetrationAllowance = float32(0.01)

	// penetrationCorrectionRate is the rate, per second, at which the overlap of two bodies
	// decays as they are pushed apart: ln(5)/0.008, which removes four fifths of an overlap
	// in 8 ms. It is a float64 so that a step of 8 ms removes exactly 0.8.
	penetrationCorrectionRate = 201.17973905426254
)

// correctionFraction returns how much of an overlap is removed over a span of time. An
// overlap decays by the time that passed and not by the number of updates it passed in, so
// that bodies come apart as fast however often the game updates. The fraction never passes
// one: an update of any length pushes bodies at most to where they touch.
func correctionFraction(elapsedMs int64) float32 {
	return float32(-stdmath.Expm1(-penetrationCorrectionRate * float64(elapsedMs) / 1000))
}

func (c Contact) ApplyImpulse() {
	for i, contact := range c.contacts {
		c.applyImpulse(contact, c.bounces[i])
	}
}

func (c Contact) applyImpulse(contact math.Vector, bounce float32) {
	r1 := contact.Sub(c.body1.Position)
	r2 := contact.Sub(c.body2.Position)

	vn := getRelativeVelocity(c.body1, c.body2, r1, r2).Dot(c.normal)
	if vn > 0 && vn >= bounce {
		return
	}

	r1n := r1.Cross(c.normal)
	r2n := r2.Cross(c.normal)
	invMassSum := c.body1.inverseMass + c.body2.inverseMass + (r1n*r1n)*c.body1.inverseInertia + (r2n*r2n)*c.body2.inverseInertia

	magnitude1 := bounce - vn
	magnitude1 /= invMassSum
	magnitude1 /= float32(len(c.contacts))

	c.body1.ApplyImpulse(c.normal.Muls(magnitude1), r1, true)
	c.body2.ApplyImpulse(c.normal.Muls(magnitude1), r2, false)

	rv := getRelativeVelocity(c.body1, c.body2, r1, r2)
	tangent := rv.Add(c.normal.Muls(-rv.Dot(c.normal))).Normalize()

	magnitude2 := -rv.Dot(tangent)
	magnitude2 /= invMassSum
	magnitude2 /= float32(len(c.contacts))

	if math.Equal(magnitude2, 0) {
		return
	}

	if math.Abs32(magnitude2) >= magnitude1*c.staticFriction {
		magnitude2 = magnitude1 * -c.dynamicFriction
	}

	c.body1.ApplyImpulse(tangent.Muls(magnitude2), r1, true)
	c.body2.ApplyImpulse(tangent.Muls(magnitude2), r2, false)
}

// Correct pushes the bodies apart by the given fraction of their overlap, each by its share
// of the mass, and stops them from closing any further.
func (c Contact) Correct(fraction float32) {
	if c.penetration < penetrationAllowance {
		return
	}

	// Correct position
	correction := c.penetration / (c.body1.inverseMass + c.body2.inverseMass) * fraction
	c.body1.Position = c.body1.Position.Add(c.normal.Muls(-c.body1.inverseMass * correction))
	c.body2.Position = c.body2.Position.Add(c.normal.Muls(+c.body2.inverseMass * correction))

	// If objects are still moving towards each other, remove that component of velocity
	velocityAlongNormal := c.body2.LinearVelocity.Sub(c.body1.LinearVelocity).Dot(c.normal)
	if velocityAlongNormal < 0 {
		correction := c.normal.Muls(velocityAlongNormal)
		invMassSum := c.body1.inverseMass + c.body2.inverseMass
		c.body1.LinearVelocity = c.body1.LinearVelocity.Add(correction.Muls(c.body1.inverseMass / invMassSum))
		c.body2.LinearVelocity = c.body2.LinearVelocity.Sub(correction.Muls(c.body2.inverseMass / invMassSum))
	}
}

func getRelativeVelocity(body1, body2 *Body, r1, r2 math.Vector) math.Vector {
	r1c := r1.CrossScalar(body1.AngularVelocity)
	r2c := r2.CrossScalar(body2.AngularVelocity)

	return body2.LinearVelocity.Add(r2c).Sub(body1.LinearVelocity).Sub(r1c)
}
