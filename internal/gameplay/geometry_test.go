package gameplay

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

func TestClosestPointOnSegment(t *testing.T) {
	for _, tc := range []struct {
		name     string
		p, a, b  math.Vector
		expected math.Vector
	}{
		{"projects onto interior", v(5, 5), v(0, 0), v(10, 0), v(5, 0)},
		{"clamps before start", v(-5, 3), v(0, 0), v(10, 0), v(0, 0)},
		{"clamps past end", v(15, -3), v(0, 0), v(10, 0), v(10, 0)},
		{"point on segment", v(3, 3), v(0, 0), v(6, 6), v(3, 3)},
		{"degenerate segment", v(4, 4), v(1, 1), v(1, 1), v(1, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertVectorNear(t, tc.expected, closestPointOnSegment(tc.p, tc.a, tc.b), 1e-4)
		})
	}
}

func TestPointToSegmentDistance(t *testing.T) {
	assert.InDelta(t, 5, pointToSegmentDistance(v(5, 5), v(0, 0), v(10, 0)), 1e-4)
	assert.InDelta(t, 5, pointToSegmentDistance(v(13, 4), v(0, 0), v(10, 0)), 1e-4)
	assert.InDelta(t, 0, pointToSegmentDistance(v(2, 0), v(0, 0), v(10, 0)), 1e-4)
}

func TestPointToTriangleDistance(t *testing.T) {
	a, b, c := v(0, 0), v(10, 0), v(0, 10)

	for _, tc := range []struct {
		name     string
		p        math.Vector
		expected float32
	}{
		{"inside", v(2, 2), 0},
		{"on edge", v(5, 0), 0},
		{"below edge", v(5, -3), 3},
		{"beyond vertex", v(-3, -4), 5},
		{"beyond hypotenuse", v(10, 10), float32(5 * stdmath.Sqrt2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.InDelta(t, tc.expected, pointToTriangleDistance(tc.p, a, b, c), 1e-3)
		})
	}
}

func TestClosestPointOnTriangle(t *testing.T) {
	a, b, c := v(0, 0), v(10, 0), v(0, 10)

	assertVectorNear(t, v(2, 2), closestPointOnTriangle(v(2, 2), a, b, c), 1e-4)
	assertVectorNear(t, v(5, 0), closestPointOnTriangle(v(5, -3), a, b, c), 1e-4)
	assertVectorNear(t, v(0, 0), closestPointOnTriangle(v(-3, -4), a, b, c), 1e-4)
	assertVectorNear(t, v(5, 5), closestPointOnTriangle(v(10, 10), a, b, c), 1e-4)
}

func TestPointInAxisAlignedBound(t *testing.T) {
	square := []math.Vector{v(0, 0), v(10, 0), v(10, 10), v(0, 10)}

	assert.True(t, pointInAxisAlignedBound(v(5, 5), square))
	assert.True(t, pointInAxisAlignedBound(v(0, 10), square), "corners are inside")
	assert.False(t, pointInAxisAlignedBound(v(-1, 5), square))
	assert.False(t, pointInAxisAlignedBound(v(5, 11), square))
}

func TestTriarea2(t *testing.T) {
	assert.Equal(t, float32(0), triarea2(v(0, 0), v(1, 1), v(2, 2)), "collinear")
	assert.Equal(t, float32(-triarea2(v(0, 0), v(10, 0), v(0, 10))), triarea2(v(0, 0), v(0, 10), v(10, 0)), "swapping points flips the sign")
	assert.InDelta(t, 200, stdmath.Abs(float64(triarea2(v(0, 0), v(10, 0), v(0, 20)))), 1e-4)
}

func TestNormalizeAngle(t *testing.T) {
	const pi = float32(stdmath.Pi)

	for _, tc := range []struct {
		in, expected float32
	}{
		{pi / 2, pi / 2},
		{0, 2 * pi},
		{-pi / 2, 3 * pi / 2},
		{5 * pi, pi},
		{2 * pi, 2 * pi},
	} {
		assert.InDelta(t, tc.expected, normalizeAngle(tc.in), 1e-4, "normalizeAngle(%v)", tc.in)
	}
}

func TestShortestAngleDiff(t *testing.T) {
	const pi = float32(stdmath.Pi)

	for _, tc := range []struct {
		from, to, expected float32
	}{
		{0, pi / 2, pi / 2},
		{pi / 2, 0, -pi / 2},
		{0.1, 2*pi - 0.1, -0.2},
		{2*pi - 0.1, 0.1, 0.2},
		{-pi / 4, pi / 4, pi / 2},
	} {
		assert.InDelta(t, tc.expected, shortestAngleDiff(tc.from, tc.to), 1e-4, "shortestAngleDiff(%v, %v)", tc.from, tc.to)
	}
}

func TestAbs(t *testing.T) {
	assert.Equal(t, 3, abs(-3))
	assert.Equal(t, 3, abs(3))
	assert.Equal(t, 0, abs(0))
}
