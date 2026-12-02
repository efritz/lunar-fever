package physics

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBodyMassAndInertia(t *testing.T) {
	for _, tc := range []struct {
		name            string
		hw, hh, density float32
	}{
		{"unit square", 1, 1, 1},
		{"wide box", 2, 1, 0.5},
		{"tall dense box", 3, 8, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := newBox(0, 0, tc.hw, tc.hh, tc.density)

			w, h := 2*tc.hw, 2*tc.hh
			mass := w * h * tc.density
			inertia := mass * (w*w + h*h) / 12

			require.NotZero(t, body.inverseMass)
			require.NotZero(t, body.inverseInertia)
			assert.InDelta(t, mass, 1/body.inverseMass, delta*float64(mass))
			assert.InDelta(t, inertia, 1/body.inverseInertia, delta*float64(inertia))
		})
	}
}

func TestNewBodyInertiaAboutCentroid(t *testing.T) {
	for _, tc := range []struct {
		name     string
		fixtures []Fixture
		inertia  float32
	}{
		{
			// A 2x4 box of mass 8 placed off the origin: 8 * (2*2 + 4*4) / 12.
			name:     "offset box",
			fixtures: []Fixture{NewBasicFixture(10, 5, 1, 2, 1, 0, 0, 0)},
			inertia:  float32(8*(4+16)) / 12,
		},
		{
			// Two 2x2 boxes of mass 4, two units either side of their shared centroid:
			// 2 * (4 * 8 / 12 + 4 * 2*2).
			name: "asymmetric pair",
			fixtures: []Fixture{
				NewBasicFixture(0, 0, 1, 1, 1, 0, 0, 0),
				NewBasicFixture(4, 0, 1, 1, 1, 0, 0, 0),
			},
			inertia: 2 * (float32(4*8)/12 + 4*4),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := NewBody("body", tc.fixtures)
			require.NotZero(t, body.inverseInertia)
			assert.InDelta(t, tc.inertia, 1/body.inverseInertia, 1e-3*float64(tc.inertia))
		})
	}
}

func TestNewBodyOctagonMass(t *testing.T) {
	apothem := float32(10)
	body := NewBody("octagon", []Fixture{NewOctagonFixture(0, 0, apothem, 2, 0, 0, 0)})

	area := 8 * apothem * apothem * float32(stdmath.Tan(stdmath.Pi/8))
	assert.InDelta(t, 2*area, 1/body.inverseMass, 1e-2)
}

func TestNewBodyStatic(t *testing.T) {
	body := newBox(0, 0, 1, 1, 0)

	assert.Zero(t, body.inverseMass)
	assert.Zero(t, body.inverseInertia)
	assert.Equal(t, math.Matrix32{M00: 1, M11: 1}, body.Rotation)
}

func TestNewBodyRecentersFixturesOnCentroid(t *testing.T) {
	t.Run("single offset fixture", func(t *testing.T) {
		body := NewBody("offset", []Fixture{NewBasicFixture(10, 5, 1, 2, 1, 0, 0, 0)})
		assert.Equal(t, "offset", body.Name)
		expected := []math.Vector{
			{X: -1, Y: -2},
			{X: 1, Y: -2},
			{X: 1, Y: 2},
			{X: -1, Y: 2},
		}
		require.Len(t, body.Fixtures[0].Vertices, len(expected))
		for i, v := range expected {
			assertVectorInDelta(t, v, body.Fixtures[0].Vertices[i])
		}
	})

	t.Run("mass weighted across fixtures", func(t *testing.T) {
		// A box of mass 12 at x=0 and a box of mass 4 at x=8: the centroid is at
		// (12*0 + 4*8) / 16 = 2.
		body := NewBody("pair", []Fixture{
			NewBasicFixture(0, 0, 1, 1, 3, 0, 0, 0),
			NewBasicFixture(8, 0, 1, 1, 1, 0, 0, 0),
		})

		require.Len(t, body.Fixtures, 2)
		assertVectorInDelta(t, math.Vector{X: -2, Y: 0}, math.Centroid(body.Fixtures[0].Vertices))
		assertVectorInDelta(t, math.Vector{X: 6, Y: 0}, math.Centroid(body.Fixtures[1].Vertices))
		assert.InDelta(t, 1.0/16, body.inverseMass, delta)
	})
}

func TestSetOrient(t *testing.T) {
	body := newBox(0, 0, 1, 1, 1)

	for _, tc := range []struct {
		radians  float32
		expected math.Vector // where (1, 0) is rotated to
	}{
		{0, math.Vector{X: 1, Y: 0}},
		{stdmath.Pi / 2, math.Vector{X: 0, Y: 1}},
		{stdmath.Pi, math.Vector{X: -1, Y: 0}},
		{-stdmath.Pi / 2, math.Vector{X: 0, Y: -1}},
		{stdmath.Pi / 4, math.Vector{X: stdmath.Sqrt2 / 2, Y: stdmath.Sqrt2 / 2}},
	} {
		body.SetOrient(tc.radians)
		assert.Equal(t, tc.radians, body.Orient)
		assertVectorInDelta(t, tc.expected, body.Rotation.Mul(math.Vector{X: 1, Y: 0}), "radians=%v", tc.radians)
	}
}

func TestForcesAccumulateAndClear(t *testing.T) {
	body := newBox(0, 0, 1, 1, 1)

	body.ApplyForce(math.Vector{X: 1, Y: 2})
	body.ApplyForce(math.Vector{X: 3, Y: -1})
	body.ApplyTorque(0.5)
	body.ApplyTorque(0.25)
	assert.Equal(t, math.Vector{X: 4, Y: 1}, body.force)
	assert.Equal(t, float32(0.75), body.torque)

	body.ClearForces()
	assert.Equal(t, math.Vector{}, body.force)
	assert.Zero(t, body.torque)
}

func TestApplyForceAt(t *testing.T) {
	force := math.Vector{X: 0, Y: 2}

	for name, tc := range map[string]struct {
		point  math.Vector
		torque float32
	}{
		"at the middle":                   {math.Vector{X: 10, Y: 20}, 0},
		"along the line through it":       {math.Vector{X: 10, Y: 50}, 0},
		"to one side turns it one way":    {math.Vector{X: 13, Y: 20}, 6},
		"to the other turns it the other": {math.Vector{X: 7, Y: 20}, -6},
		"off the body, by the arm alone":  {math.Vector{X: 110, Y: -400}, 200},
	} {
		t.Run(name, func(t *testing.T) {
			body := newBox(10, 20, 1, 1, 1)
			body.ApplyForceAt(force, tc.point)

			assert.Equal(t, force, body.force, "the body is pushed as it would be at its middle")
			assert.Equal(t, tc.torque, body.torque)
		})
	}

	// The turn has the sign that an impulse at the same point gives.
	pushed, struck := newBox(10, 20, 1, 1, 1), newBox(10, 20, 1, 1, 1)
	pushed.ApplyForceAt(force, math.Vector{X: 13, Y: 20})
	struck.ApplyImpulse(force, math.Vector{X: 3, Y: 0}, false)
	assert.Positive(t, pushed.torque)
	assert.Positive(t, struck.AngularVelocity)

	// Forces at two points add up, as do their turns.
	body := newBox(0, 0, 1, 1, 1)
	body.ApplyForceAt(math.Vector{Y: 1}, math.Vector{X: 1})
	body.ApplyForceAt(math.Vector{Y: -1}, math.Vector{X: -1})
	assert.Equal(t, math.Vector{}, body.force, "a couple moves nothing")
	assert.Equal(t, float32(2), body.torque)
}

// Nothing clears the forces of a static body, so it is given none to keep.
func TestStaticBodyTakesNoForce(t *testing.T) {
	wall := newBox(0, 0, 1, 1, 0)

	wall.ApplyForce(math.Vector{X: 1, Y: 2})
	wall.ApplyForceAt(math.Vector{X: 1, Y: 2}, math.Vector{X: 5, Y: 5})
	wall.ApplyTorque(0.5)

	assert.Equal(t, math.Vector{}, wall.force)
	assert.Zero(t, wall.torque)
}

func TestBodyApplyImpulse(t *testing.T) {
	// Mass 4 (inverse 0.25), inertia 4*(4+4)/12 = 8/3 (inverse 0.375).
	for _, tc := range []struct {
		name            string
		impulse         math.Vector
		contact         math.Vector
		negative        bool
		expectedLinear  math.Vector
		expectedAngular float32
	}{
		{
			name:           "through center",
			impulse:        math.Vector{X: 2, Y: 0},
			expectedLinear: math.Vector{X: 0.5, Y: 0},
		},
		{
			name:           "negated",
			impulse:        math.Vector{X: 2, Y: 0},
			negative:       true,
			expectedLinear: math.Vector{X: -0.5, Y: 0},
		},
		{
			name:            "off center",
			impulse:         math.Vector{X: 0, Y: 2},
			contact:         math.Vector{X: 1, Y: 0},
			expectedLinear:  math.Vector{X: 0, Y: 0.5},
			expectedAngular: 0.375 * 2,
		},
		{
			name:            "off center negated",
			impulse:         math.Vector{X: 0, Y: 2},
			contact:         math.Vector{X: 1, Y: 0},
			negative:        true,
			expectedLinear:  math.Vector{X: 0, Y: -0.5},
			expectedAngular: -0.375 * 2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := newBox(0, 0, 1, 1, 1)
			body.ApplyImpulse(tc.impulse, tc.contact, tc.negative)

			assertVectorInDelta(t, tc.expectedLinear, body.LinearVelocity)
			assert.InDelta(t, tc.expectedAngular, body.AngularVelocity, delta)
		})
	}
}

func TestBodyApplyImpulseStatic(t *testing.T) {
	body := newBox(0, 0, 1, 1, 0)
	body.ApplyImpulse(math.Vector{X: 5, Y: 5}, math.Vector{X: 1, Y: 0}, false)

	assert.Equal(t, math.Vector{}, body.LinearVelocity)
	assert.Zero(t, body.AngularVelocity)
}

func TestBounds(t *testing.T) {
	body := newBox(10, 20, 2, 1, 1)

	type bound struct{ x1, y1, x2, y2 float32 }
	toBound := func(r math.Rect) bound { return bound{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y} }
	check := func(t *testing.T, expected, actual bound) {
		t.Helper()
		assert.InDelta(t, expected.x1, actual.x1, delta)
		assert.InDelta(t, expected.y1, actual.y1, delta)
		assert.InDelta(t, expected.x2, actual.x2, delta)
		assert.InDelta(t, expected.y2, actual.y2, delta)
	}

	t.Run("unrotated", func(t *testing.T) {
		check(t, bound{8, 19, 12, 21}, toBound(body.NonorientedBound()))
		check(t, bound{8, 19, 12, 21}, toBound(body.CoverBound()))
	})

	t.Run("rotated a quarter turn", func(t *testing.T) {
		body.SetOrient(stdmath.Pi / 2)
		check(t, bound{8, 19, 12, 21}, toBound(body.NonorientedBound()))
		check(t, bound{9, 18, 11, 22}, toBound(body.CoverBound()))
	})

	t.Run("rotated an eighth turn", func(t *testing.T) {
		body.SetOrient(stdmath.Pi / 4)
		// The corners (+-2, +-1) reach 3/sqrt(2) along each axis.
		r := float32(3 / stdmath.Sqrt2)
		check(t, bound{10 - r, 20 - r, 10 + r, 20 + r}, toBound(body.CoverBound()))
	})

	t.Run("multiple fixtures", func(t *testing.T) {
		pair := NewBody("pair", []Fixture{
			NewBasicFixture(0, 0, 1, 1, 1, 0, 0, 0),
			NewBasicFixture(4, 0, 1, 1, 1, 0, 0, 0),
		})
		check(t, bound{-3, -1, 3, 1}, toBound(pair.CoverBound()))
	})
}
