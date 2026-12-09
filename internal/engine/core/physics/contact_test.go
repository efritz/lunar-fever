package physics

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newContactBetween(body1, body2 *Body) *Contact {
	contact, ok := NewContact(body1.Fixtures[0], body2.Fixtures[0])
	if !ok {
		return nil
	}

	return &contact
}

func TestNewContactMisses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		x2, y2 float32
	}{
		{"separated horizontally", 3, 0},
		{"separated vertically", 0, -2.5},
		{"separated diagonally", 2.1, 2.1},
		{"touching edges", 2, 0},
		{"touching corners", 2, 2},
		{"far away", 100, -100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body1 := newBox(0, 0, 1, 1, 1)
			body2 := newBox(tc.x2, tc.y2, 1, 1, 1)

			assert.Nil(t, newContactBetween(body1, body2))
			assert.Nil(t, newContactBetween(body2, body1))
		})
	}
}

func TestNewContactMissesRotatedNearMiss(t *testing.T) {
	// A box rotated by an eighth turn sits diagonally off the corner of another. Its edge
	// x+y = 3.6-sqrt(2) clears the corner (1, 1), though its bound overlaps the box.
	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.8, 1.8, 1, 1, 1)
	body2.SetOrient(stdmath.Pi / 4)

	assert.Nil(t, newContactBetween(body1, body2))
}

func TestNewContactAxisAlignedOverlap(t *testing.T) {
	for _, tc := range []struct {
		name                string
		x2, y2              float32
		expectedNormal      math.Vector
		expectedPenetration float32
		expectedContacts    []math.Vector
	}{
		{
			name:                "right",
			x2:                  1.5,
			expectedNormal:      math.Vector{X: 1, Y: 0},
			expectedPenetration: 0.5,
			expectedContacts:    []math.Vector{{X: 1, Y: -1}, {X: 1, Y: 1}},
		},
		{
			name:                "left",
			x2:                  -1.75,
			expectedNormal:      math.Vector{X: -1, Y: 0},
			expectedPenetration: 0.25,
			expectedContacts:    []math.Vector{{X: -1, Y: -1}, {X: -1, Y: 1}},
		},
		{
			name:                "below",
			y2:                  1.9,
			expectedNormal:      math.Vector{X: 0, Y: 1},
			expectedPenetration: 0.1,
			expectedContacts:    []math.Vector{{X: -1, Y: 1}, {X: 1, Y: 1}},
		},
		{
			name:                "above and offset",
			x2:                  1,
			y2:                  -1.5,
			expectedNormal:      math.Vector{X: 0, Y: -1},
			expectedPenetration: 0.5,
			expectedContacts:    []math.Vector{{X: 0, Y: -1}, {X: 1, Y: -1}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body1 := newBox(0, 0, 1, 1, 1)
			body2 := newBox(tc.x2, tc.y2, 1, 1, 1)

			contact := newContactBetween(body1, body2)
			require.NotNil(t, contact)

			// The normal always points from body1 toward body2.
			assert.Same(t, body1, contact.body1)
			assert.Same(t, body2, contact.body2)
			assertVectorInDelta(t, tc.expectedNormal, contact.normal)
			assert.InDelta(t, tc.expectedPenetration, contact.penetration, delta)
			assert.ElementsMatch(t, tc.expectedContacts, roundAll(contact.points()))

			// Swapping the bodies flips the normal but finds the same manifold.
			swapped := newContactBetween(body2, body1)
			require.NotNil(t, swapped)
			assert.Same(t, body2, swapped.body1)
			assert.Same(t, body1, swapped.body2)
			assertVectorInDelta(t, tc.expectedNormal.Neg(), swapped.normal)
			assert.InDelta(t, tc.expectedPenetration, swapped.penetration, delta)
		})
	}
}

func TestNewContactPicksAxisOfLeastPenetration(t *testing.T) {
	// Overlapping by 0.5 on x and 1.5 on y resolves along x.
	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0.5, 1, 1, 1)

	contact := newContactBetween(body1, body2)
	require.NotNil(t, contact)
	assertVectorInDelta(t, math.Vector{X: 1, Y: 0}, contact.normal)
	assert.InDelta(t, 0.5, contact.penetration, delta)
}

func TestNewContactRotatedCorner(t *testing.T) {
	// A box rotated by an eighth turn pokes its left corner 0.2 into the right face of
	// another box, which yields a single contact point at that corner.
	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(0.8+stdmath.Sqrt2, 0, 1, 1, 1)
	body2.SetOrient(stdmath.Pi / 4)

	contact := newContactBetween(body1, body2)
	require.NotNil(t, contact)
	assertVectorInDelta(t, math.Vector{X: 1, Y: 0}, contact.normal)
	assert.InDelta(t, 0.2, contact.penetration, delta)
	require.Len(t, contact.points(), 1)
	assertVectorInDelta(t, math.Vector{X: 0.8, Y: 0}, contact.points()[0])
}

func TestNewContactOctagonAgainstBox(t *testing.T) {
	scientist := NewBody("octagon", []Fixture{NewOctagonFixture(0, 0, 10, 1, 0, 0, 0)})
	wall := newBox(10+32-3, 0, 32, 32, 0)

	contact := newContactBetween(scientist, wall)
	require.NotNil(t, contact)
	assertVectorInDelta(t, math.Vector{X: 1, Y: 0}, contact.normal)
	assert.InDelta(t, 3, contact.penetration, delta)
	require.Len(t, contact.points(), 2)

	wall.Position.X += 3
	assert.Nil(t, newContactBetween(scientist, wall), "flush against the wall")
}

func TestNewContactMaterial(t *testing.T) {
	body1 := newBoxWithMaterial(0, 0, 1, 1, 1, 0.2, 0.25, 0.16)
	body2 := newBoxWithMaterial(1.5, 0, 1, 1, 1, 0.6, 0.64, 0.04)

	contact := newContactBetween(body1, body2)
	require.NotNil(t, contact)

	// Restitution takes the larger of the two; friction takes the geometric mean.
	assert.InDelta(t, 0.6, contact.restitution, delta)
	assert.InDelta(t, 0.4, contact.staticFriction, delta)
	assert.InDelta(t, 0.08, contact.dynamicFriction, delta)
}

func TestGreaterThan(t *testing.T) {
	for _, tc := range []struct {
		a, b     float32
		expected bool
	}{
		{-0.1, -0.5, true},
		{-0.5, -0.1, false},
		{-0.5, -0.5, false},   // ties favor the second
		{-0.479, -0.5, true},  // within the relative bias
		{-0.481, -0.5, false}, // just outside it
	} {
		assert.Equal(t, tc.expected, greaterThan(tc.a, tc.b), "greaterThan(%v, %v)", tc.a, tc.b)
	}
}

func TestClip(t *testing.T) {
	normal := math.Vector{X: 1, Y: 0}
	point := math.Vector{X: 0, Y: 0}

	for _, tc := range []struct {
		name       string
		v1, v2     math.Vector
		expectedV1 math.Vector
		expectedV2 math.Vector
		expectedOK bool
	}{
		{
			name:       "both in front",
			v1:         math.Vector{X: 1, Y: 0},
			v2:         math.Vector{X: 2, Y: 5},
			expectedV1: math.Vector{X: 1, Y: 0},
			expectedV2: math.Vector{X: 2, Y: 5},
			expectedOK: true,
		},
		{
			name:       "both behind",
			v1:         math.Vector{X: -1, Y: 0},
			v2:         math.Vector{X: -2, Y: 5},
			expectedV1: math.Vector{X: -1, Y: 0},
			expectedV2: math.Vector{X: -2, Y: 5},
			expectedOK: false,
		},
		{
			name:       "second behind",
			v1:         math.Vector{X: 1, Y: 0},
			v2:         math.Vector{X: -3, Y: 4},
			expectedV1: math.Vector{X: 1, Y: 0},
			expectedV2: math.Vector{X: 0, Y: 1},
			expectedOK: true,
		},
		{
			name:       "first behind",
			v1:         math.Vector{X: -3, Y: 4},
			v2:         math.Vector{X: 1, Y: 0},
			expectedV1: math.Vector{X: 1, Y: 0},
			expectedV2: math.Vector{X: 0, Y: 1},
			expectedOK: true,
		},
		{
			name:       "one on the plane",
			v1:         math.Vector{X: 0, Y: 3},
			v2:         math.Vector{X: 2, Y: 3},
			expectedV1: math.Vector{X: 0, Y: 3},
			expectedV2: math.Vector{X: 2, Y: 3},
			expectedOK: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v1, v2, ok := clip(normal, point, tc.v1, tc.v2)
			assert.Equal(t, tc.expectedOK, ok)
			assertVectorInDelta(t, tc.expectedV1, v1)
			assertVectorInDelta(t, tc.expectedV2, v2)
		})
	}
}

func TestSupportPointAndIncidentFace(t *testing.T) {
	body := newBox(5, 5, 1, 1, 1)
	fixture := body.Fixtures[0]

	// Vertices: 0 top-left, 1 top-right, 2 bottom-right, 3 bottom-left.
	assert.Equal(t, 1, getSupportPoint(fixture, math.Vector{X: 1, Y: -1}))
	assert.Equal(t, 3, getSupportPoint(fixture, math.Vector{X: -1, Y: 1}))

	// Normals: 0 up, 1 right, 2 down, 3 left. The incident face opposes the normal.
	assert.Equal(t, 3, findIncidentFace(fixture, math.Vector{X: 1, Y: 0}))
	assert.Equal(t, 0, findIncidentFace(fixture, math.Vector{X: 0, Y: 1}))
}

func TestContactApplyImpulseHeadOnInelastic(t *testing.T) {
	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: 1, Y: 0}
	body2.LinearVelocity = math.Vector{X: -1, Y: 0}

	contact := newContactBetween(body1, body2)
	require.NotNil(t, contact)
	require.Len(t, contact.points(), 2)

	for range impulsePasses {
		contact.ApplyImpulse()
	}

	// Momentum is conserved exactly, and the passes bring the bodies close to rest.
	assertVectorInDelta(t, math.Vector{}, body1.LinearVelocity.Add(body2.LinearVelocity))
	assert.InDelta(t, 0, body1.AngularVelocity+body2.AngularVelocity, delta)
	assert.InDelta(t, 0, body1.LinearVelocity.X, 1e-2)
	assert.InDelta(t, 0, body1.LinearVelocity.Y, delta)
	assert.InDelta(t, 0, body1.AngularVelocity, 1e-2)
}

func TestContactApplyImpulseRestitutionSingleContact(t *testing.T) {
	for _, tc := range []struct {
		name        string
		restitution float32
		expected    float32 // velocity of body1 along x after resolution
	}{
		{"inelastic", 0, 0},
		{"elastic", 1, -1},
		{"half elastic", 0.5, -0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A corner of a rotated box hits a face head on through both centers, so the
			// manifold has a single point and no torque.
			body1 := newBoxWithMaterial(0, 0, 1, 1, 1, tc.restitution, 0, 0)
			body2 := newBoxWithMaterial(0.8+stdmath.Sqrt2, 0, 1, 1, 1, tc.restitution, 0, 0)
			body2.SetOrient(stdmath.Pi / 4)
			body1.LinearVelocity = math.Vector{X: 1, Y: 0}
			body2.LinearVelocity = math.Vector{X: -1, Y: 0}

			contact := newContactBetween(body1, body2)
			require.NotNil(t, contact)
			require.Len(t, contact.points(), 1)

			for range impulsePasses {
				contact.ApplyImpulse()
			}

			assertVectorInDelta(t, math.Vector{X: tc.expected}, body1.LinearVelocity)
			assertVectorInDelta(t, math.Vector{X: -tc.expected}, body2.LinearVelocity)
			assert.InDelta(t, 0, body1.AngularVelocity, delta)
			assert.InDelta(t, 0, body2.AngularVelocity, delta)
		})
	}
}

func TestContactApplyImpulseRestitutionTwoContacts(t *testing.T) {
	for _, tc := range []struct {
		name        string
		restitution float32
		expected    float32 // velocity of body1 along x after resolution
	}{
		{"inelastic", 0, 0},
		{"elastic", 1, -1},
		{"half elastic", 0.5, -0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Two equal boxes meet face to face, so the manifold has two points.
			body1 := newBoxWithMaterial(0, 0, 1, 1, 1, tc.restitution, 0, 0)
			body2 := newBoxWithMaterial(1.5, 0, 1, 1, 1, tc.restitution, 0, 0)
			body1.LinearVelocity = math.Vector{X: 1, Y: 0}
			body2.LinearVelocity = math.Vector{X: -1, Y: 0}

			contact := newContactBetween(body1, body2)
			require.NotNil(t, contact)
			require.Len(t, contact.points(), 2)

			for range impulsePasses {
				contact.ApplyImpulse()
			}

			assertVectorInDelta(t, math.Vector{}, body1.LinearVelocity.Add(body2.LinearVelocity))
			assert.InDelta(t, tc.expected, body1.LinearVelocity.X, 1e-2)
			assert.InDelta(t, 0, body1.LinearVelocity.Y, delta)
			assert.InDelta(t, 0, body1.AngularVelocity, 1e-2)
		})
	}
}

func TestContactApplyImpulseSeparating(t *testing.T) {
	body1 := newBox(0, 0, 1, 1, 1)
	body2 := newBox(1.5, 0, 1, 1, 1)
	body1.LinearVelocity = math.Vector{X: -1, Y: 0}
	body2.LinearVelocity = math.Vector{X: 1, Y: 0.5}

	contact := newContactBetween(body1, body2)
	require.NotNil(t, contact)
	contact.ApplyImpulse()

	assert.Equal(t, math.Vector{X: -1, Y: 0}, body1.LinearVelocity)
	assert.Equal(t, math.Vector{X: 1, Y: 0.5}, body2.LinearVelocity)
	assert.Zero(t, body1.AngularVelocity)
	assert.Zero(t, body2.AngularVelocity)
}

func TestContactApplyImpulseAgainstStaticBody(t *testing.T) {
	body := newBox(0, 0, 1, 1, 1)
	wall := newBox(1.5, 0, 1, 1, 0)
	body.LinearVelocity = math.Vector{X: 2, Y: 0}

	contact := newContactBetween(body, wall)
	require.NotNil(t, contact)
	for range impulsePasses {
		contact.ApplyImpulse()
	}

	assert.InDelta(t, 0, body.LinearVelocity.X, 1e-2)
	assert.Equal(t, math.Vector{}, wall.LinearVelocity)
	assert.Zero(t, wall.AngularVelocity)
}

func TestContactApplyImpulseFriction(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		staticFriction         float32
		dynamicFriction        float32
		expectTangentialFrozen bool
	}{
		{"frictionless keeps sliding", 0, 0, false},
		{"high static friction sticks", 10, 10, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A box falling onto and sliding along a static floor.
			body := newBoxWithMaterial(0, 0, 1, 1, 1, 0, tc.staticFriction, tc.dynamicFriction)
			floor := newBoxWithMaterial(0, 1.9, 4, 1, 0, 0, tc.staticFriction, tc.dynamicFriction)
			body.LinearVelocity = math.Vector{X: 0.1, Y: 1}

			contact := newContactBetween(body, floor)
			require.NotNil(t, contact)
			assertVectorInDelta(t, math.Vector{X: 0, Y: 1}, contact.normal)
			for range impulsePasses {
				contact.ApplyImpulse()
			}

			if tc.expectTangentialFrozen {
				assert.InDelta(t, 0, body.LinearVelocity.X, 1e-2)
			} else {
				assert.InDelta(t, 0.1, body.LinearVelocity.X, delta)
			}
			assert.LessOrEqual(t, body.LinearVelocity.Y, float32(1e-2))
		})
	}
}

func TestContactApplyImpulseDynamicFrictionSlows(t *testing.T) {
	body := newBoxWithMaterial(0, 0, 1, 1, 1, 0, 0.1, 0.1)
	floor := newBoxWithMaterial(0, 1.9, 4, 1, 0, 0, 0.1, 0.1)
	body.LinearVelocity = math.Vector{X: 1, Y: 1}

	contact := newContactBetween(body, floor)
	require.NotNil(t, contact)
	contact.ApplyImpulse()

	assert.Less(t, body.LinearVelocity.X, float32(1))
	assert.Greater(t, body.LinearVelocity.X, float32(0))
}

// TestCorrectionFractionOfTheSimulatorStep checks that a step of 8 ms, which the simulator
// and the tests of the world take, removes exactly the four fifths that every update once
// did, so that what they produce did not change when the correction came to depend on time.
func TestCorrectionFractionOfTheSimulatorStep(t *testing.T) {
	assert.Equal(t, float32(0.8), correctionFraction(8))
}

func TestCorrectionFractionGrowsWithTimeAndNeverPassesOne(t *testing.T) {
	assert.Equal(t, float32(0), correctionFraction(0))

	previous := float32(0)
	for _, elapsedMs := range []int64{1, 2, 4, 8, 16, 32, 64} {
		fraction := correctionFraction(elapsedMs)
		assert.Greater(t, fraction, previous, "more of an overlap is removed in %d ms than in less", elapsedMs)
		previous = fraction
	}

	for _, elapsedMs := range []int64{100, 1000, 60000} {
		assert.LessOrEqual(t, correctionFraction(elapsedMs), float32(1), "no more than the overlap is removed in %d ms", elapsedMs)
	}
}

func TestContactCorrect(t *testing.T) {
	t.Run("equal masses split the correction", func(t *testing.T) {
		body1 := newBox(0, 0, 1, 1, 1)
		body2 := newBox(1.5, 0, 1, 1, 1)

		contact := newContactBetween(body1, body2)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		// A step of 8 ms removes 80% of the 0.5 penetration, split evenly.
		assertVectorInDelta(t, math.Vector{X: -0.2, Y: 0}, body1.Position)
		assertVectorInDelta(t, math.Vector{X: 1.7, Y: 0}, body2.Position)
	})

	t.Run("static body does not move", func(t *testing.T) {
		body := newBox(0, 0, 1, 1, 1)
		wall := newBox(1.5, 0, 1, 1, 0)

		contact := newContactBetween(body, wall)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		assertVectorInDelta(t, math.Vector{X: -0.4, Y: 0}, body.Position)
		assert.Equal(t, math.Vector{X: 1.5, Y: 0}, wall.Position)
	})

	t.Run("heavier body moves less", func(t *testing.T) {
		light := newBox(0, 0, 1, 1, 1)
		heavy := newBox(1.5, 0, 1, 1, 3)

		contact := newContactBetween(light, heavy)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		assertVectorInDelta(t, math.Vector{X: -0.3, Y: 0}, light.Position)
		assertVectorInDelta(t, math.Vector{X: 1.6, Y: 0}, heavy.Position)
	})

	t.Run("approaching velocity is removed", func(t *testing.T) {
		body1 := newBox(0, 0, 1, 1, 1)
		body2 := newBox(1.5, 0, 1, 1, 1)
		body1.LinearVelocity = math.Vector{X: 1, Y: 0.5}
		body2.LinearVelocity = math.Vector{X: -1, Y: 0}

		contact := newContactBetween(body1, body2)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		assertVectorInDelta(t, math.Vector{X: 0, Y: 0.5}, body1.LinearVelocity)
		assertVectorInDelta(t, math.Vector{X: 0, Y: 0}, body2.LinearVelocity)
	})

	t.Run("separating velocity is kept", func(t *testing.T) {
		body1 := newBox(0, 0, 1, 1, 1)
		body2 := newBox(1.5, 0, 1, 1, 1)
		body1.LinearVelocity = math.Vector{X: -1, Y: 0}

		contact := newContactBetween(body1, body2)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		assert.Equal(t, math.Vector{X: -1, Y: 0}, body1.LinearVelocity)
	})

	t.Run("penetration within allowance is ignored", func(t *testing.T) {
		body1 := newBox(0, 0, 1, 1, 1)
		body2 := newBox(2-penetrationAllowance/2, 0, 1, 1, 1)
		body1.LinearVelocity = math.Vector{X: 1, Y: 0}

		contact := newContactBetween(body1, body2)
		require.NotNil(t, contact)
		contact.Correct(correctionFraction(8))

		assert.Equal(t, math.Vector{}, body1.Position)
		assert.Equal(t, math.Vector{X: 1, Y: 0}, body1.LinearVelocity)
	})
}

func roundAll(vectors []math.Vector) []math.Vector {
	rounded := make([]math.Vector, 0, len(vectors))
	for _, v := range vectors {
		rounded = append(rounded, math.Vector{
			X: float32(stdmath.Round(float64(v.X)*1e3) / 1e3),
			Y: float32(stdmath.Round(float64(v.Y)*1e3) / 1e3),
		})
	}
	return rounded
}

func TestTheSecondFixtureGivesTheReferenceFaceOfATie(t *testing.T) {
	assert.False(t, greaterThan(-1, -1), "equal depths go to the second")
	assert.False(t, greaterThan(-0.97, -1), "and a first that is shallower by less than 4%")
	assert.True(t, greaterThan(-0.9, -1), "the first needs to be shallower by more")
	assert.True(t, greaterThan(-1, -2))
}
