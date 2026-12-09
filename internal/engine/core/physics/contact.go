package physics

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
)

// Contact is where two fixtures touch. It is a value that holds its points in place, so
// that finding the contacts of a step allocates nothing: two faces meet at no more than
// two points.
type Contact struct {
	body1           *Body
	body2           *Body
	contacts        [2]math.Vector
	bounces         [2]float32
	count           int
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

// NewContact returns the contact between two fixtures, each where its body is. The flag is
// false if they do not touch.
func NewContact(fixture1, fixture2 Fixture) (Contact, bool) {
	penetration1 := queryFaceDirections(fixture1, fixture2)
	if penetration1.distance >= 0 {
		return Contact{}, false
	}

	penetration2 := queryFaceDirections(fixture2, fixture1)
	if penetration2.distance >= 0 {
		return Contact{}, false
	}

	if greaterThan(penetration1.distance, penetration2.distance) {
		return newContact(fixture1, fixture2, penetration1.index, false)
	} else {
		return newContact(fixture2, fixture1, penetration2.index, true)
	}
}

// greaterThan returns true if the penetration a is shallow enough, against b, for the first
// fixture to give the reference face. Both are negative, the depth of the overlap along the best
// axis of each fixture, so that a is shallower the closer it is to zero.
//
// The comparison is weighted and is not a plain a > b. Two fixtures that overlap about the same
// along an axis of each (a box resting flat on a box, a corner into a corner) would otherwise
// swap which of them gives the reference face on every update, as rounding decides, and the
// normal of the contact with it. The weights make the second fixture the reference unless the
// first is shallower by about 4%, so a pair that is a tie one way or the other chooses the same
// face from one update to the next. They are the constants of Randy Gaul's ImpulseEngine
// (`BiasGreaterThan`), and are not tuned for this engine.
func greaterThan(a, b float32) bool {
	const (
		biasRelative = 0.95
		biasAbsolute = 0.01
	)

	return a >= b*biasRelative+a*biasAbsolute
}

func newContact(ref, inc Fixture, refIndex int, flipped bool) (Contact, bool) {
	refBody, incBody := ref.body, inc.body
	incIndex := findIncidentFace(inc, ref.NormalInWorldSpace(refIndex))

	refv1 := ref.VertexInWorldSpace(refIndex)
	refv2 := ref.VertexInWorldSpace((refIndex + 1) % len(ref.Vertices))

	incv1 := inc.VertexInWorldSpace(incIndex)
	incv2 := inc.VertexInWorldSpace((incIndex + 1) % len(inc.Vertices))

	refFaceNormal := ref.NormalInWorldSpace(refIndex)
	sideNormal1 := refFaceNormal.Orthogonalize()
	sideNormal2 := refFaceNormal.Orthogonalize().Neg()

	incv1, incv2, clip1 := clip(sideNormal2, refv1, incv1, incv2)
	incv1, incv2, clip2 := clip(sideNormal1, refv2, incv1, incv2)

	if !clip1 || !clip2 {
		return Contact{}, false
	}

	penetration := float32(0)
	var contacts [2]math.Vector
	count := 0

	d1 := refFaceNormal.Dot(incv1) - refFaceNormal.Dot(refv1)
	d2 := refFaceNormal.Dot(incv2) - refFaceNormal.Dot(refv2)

	if d1 <= 0 {
		penetration += -d1
		contacts[count] = incv1
		count++
	}

	if d2 <= 0 {
		penetration += -d2
		contacts[count] = incv2
		count++
	}

	if count == 0 {
		return Contact{}, false
	}

	var c Contact
	if !flipped {
		c = Contact{
			body1:           refBody,
			body2:           incBody,
			contacts:        contacts,
			count:           count,
			penetration:     penetration / float32(count),
			normal:          refFaceNormal,
			restitution:     max(inc.restitution, ref.restitution),
			staticFriction:  math.Sqrt32(inc.staticFriction * ref.staticFriction),
			dynamicFriction: math.Sqrt32(inc.dynamicFriction * ref.dynamicFriction),
		}
	} else {
		c = Contact{
			body1:           incBody,
			body2:           refBody,
			contacts:        contacts,
			count:           count,
			penetration:     penetration / float32(count),
			normal:          refFaceNormal.Neg(),
			restitution:     max(inc.restitution, ref.restitution),
			staticFriction:  math.Sqrt32(inc.staticFriction * ref.staticFriction),
			dynamicFriction: math.Sqrt32(inc.dynamicFriction * ref.dynamicFriction),
		}
	}

	// The speed at which each contact point should separate is fixed by how fast the bodies
	// approach before any impulses are applied. Deriving it from the velocity during the solver
	// passes would scale the bounce down with every one.
	for i, contact := range c.points() {
		r1 := contact.Sub(c.body1.Position)
		r2 := contact.Sub(c.body2.Position)

		if vn := getRelativeVelocity(c.body1, c.body2, r1, r2).Dot(c.normal); vn < 0 {
			c.bounces[i] = -vn * c.restitution
		}
	}

	return c, true
}

// points returns the points at which the fixtures touch.
func (c *Contact) points() []math.Vector {
	return c.contacts[:c.count]
}

func queryFaceDirections(fixture1, fixture2 Fixture) penetrationQueryResult {
	bestIndex := 0
	bestDistance := float32(-stdmath.MaxFloat32)

	for i := range fixture1.Vertices {
		face := fixture1.NormalInWorldSpace(i)
		support := fixture2.VertexInWorldSpace(getSupportPoint(fixture2, face.Neg()))
		distance := face.Dot(support) - face.Dot(fixture1.VertexInWorldSpace(i))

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

func getSupportPoint(fixture Fixture, direction math.Vector) int {
	bestIndex := 0
	bestDistance := float32(-stdmath.MaxFloat32)

	for i := range fixture.Vertices {
		distance := fixture.VertexInWorldSpace(i).Dot(direction)

		if distance > bestDistance {
			bestIndex = i
			bestDistance = distance
		}
	}

	return bestIndex
}

func findIncidentFace(fixture Fixture, normal math.Vector) int {
	bestIndex := 0
	bestDistance := float32(stdmath.MaxFloat32)

	for i := range fixture.Vertices {
		distance := normal.Dot(fixture.NormalInWorldSpace(i))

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

func (c *Contact) ApplyImpulse() {
	for i, contact := range c.points() {
		c.applyImpulse(contact, c.bounces[i])
	}
}

func (c *Contact) applyImpulse(contact math.Vector, bounce float32) {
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
	magnitude1 /= float32(c.count)

	c.body1.ApplyImpulse(c.normal.Muls(magnitude1), r1, true)
	c.body2.ApplyImpulse(c.normal.Muls(magnitude1), r2, false)

	rv := getRelativeVelocity(c.body1, c.body2, r1, r2)
	tangent := rv.Add(c.normal.Muls(-rv.Dot(c.normal))).Normalize()

	magnitude2 := -rv.Dot(tangent)
	magnitude2 /= invMassSum
	magnitude2 /= float32(c.count)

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
func (c *Contact) Correct(fraction float32) {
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
