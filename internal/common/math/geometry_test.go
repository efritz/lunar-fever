package math

import (
	stdmath "math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func pt(x, y float32) Vector { return Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

func TestClosestPointOnSegment(t *testing.T) {
	for _, tc := range []struct {
		name     string
		p, a, b  Vector
		expected Vector
	}{
		{"projects onto interior", pt(5, 5), pt(0, 0), pt(10, 0), pt(5, 0)},
		{"clamps before start", pt(-5, 3), pt(0, 0), pt(10, 0), pt(0, 0)},
		{"clamps past end", pt(15, -3), pt(0, 0), pt(10, 0), pt(10, 0)},
		{"point on segment", pt(3, 3), pt(0, 0), pt(6, 6), pt(3, 3)},
		{"degenerate segment", pt(4, 4), pt(1, 1), pt(1, 1), pt(1, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertVectorNear(t, tc.expected, ClosestPointOnSegment(tc.p, tc.a, tc.b), 1e-4)
		})
	}
}

func TestPointToSegmentDistance(t *testing.T) {
	assert.InDelta(t, 5, PointToSegmentDistance(pt(5, 5), pt(0, 0), pt(10, 0)), 1e-4)
	assert.InDelta(t, 5, PointToSegmentDistance(pt(13, 4), pt(0, 0), pt(10, 0)), 1e-4)
	assert.InDelta(t, 0, PointToSegmentDistance(pt(2, 0), pt(0, 0), pt(10, 0)), 1e-4)
}

func TestPointToTriangleDistance(t *testing.T) {
	a, b, c := pt(0, 0), pt(10, 0), pt(0, 10)

	for _, tc := range []struct {
		name     string
		p        Vector
		expected float32
	}{
		{"inside", pt(2, 2), 0},
		{"on edge", pt(5, 0), 0},
		{"below edge", pt(5, -3), 3},
		{"beyond vertex", pt(-3, -4), 5},
		{"beyond hypotenuse", pt(10, 10), float32(5 * stdmath.Sqrt2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.InDelta(t, tc.expected, PointToTriangleDistance(tc.p, a, b, c), 1e-3)
		})
	}
}

func TestClosestPointOnTriangle(t *testing.T) {
	a, b, c := pt(0, 0), pt(10, 0), pt(0, 10)

	assertVectorNear(t, pt(2, 2), ClosestPointOnTriangle(pt(2, 2), a, b, c), 1e-4)
	assertVectorNear(t, pt(5, 0), ClosestPointOnTriangle(pt(5, -3), a, b, c), 1e-4)
	assertVectorNear(t, pt(0, 0), ClosestPointOnTriangle(pt(-3, -4), a, b, c), 1e-4)
	assertVectorNear(t, pt(5, 5), ClosestPointOnTriangle(pt(10, 10), a, b, c), 1e-4)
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
		assert.InDelta(t, tc.expected, NormalizeAngle(tc.in), 1e-4, "NormalizeAngle(%v)", tc.in)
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
		assert.InDelta(t, tc.expected, ShortestAngleDiff(tc.from, tc.to), 1e-4, "ShortestAngleDiff(%v, %v)", tc.from, tc.to)
	}
}

func TestDistanceAlongPath(t *testing.T) {
	path := []Vector{pt(0, 0), pt(100, 0), pt(100, 100)}

	for _, tc := range []struct {
		point    Vector
		expected float32
	}{
		{pt(0, 0), 0},
		{pt(50, 10), 50},
		{pt(100, 0), 100},
		{pt(110, 50), 150},
		{pt(100, 200), 200},
		{pt(-50, 0), 0},
	} {
		assert.InDelta(t, tc.expected, DistanceAlongPath(path, tc.point), 1e-3, "DistanceAlongPath(%v)", tc.point)
	}

	assert.Equal(t, float32(0), DistanceAlongPath(path[:1], pt(5, 5)))
}

func TestTruncatePath(t *testing.T) {
	path := []Vector{pt(0, 0), pt(100, 0), pt(100, 100)}

	for _, tc := range []struct {
		length   float32
		expected []Vector
	}{
		{50, []Vector{pt(50, 0)}},
		{100, []Vector{pt(100, 0)}},
		{150, []Vector{pt(100, 0), pt(100, 50)}},
		{500, []Vector{pt(100, 0), pt(100, 100)}},
	} {
		assert.Equal(t, tc.expected, TruncatePath(path, tc.length), "TruncatePath(%v)", tc.length)
	}

	assert.Equal(t, []Vector{pt(0, 0)}, TruncatePath(path[:1], 10), "a path with no waypoints is where the npc is")
}

func TestRotateAndUnitVector(t *testing.T) {
	assertVectorNear(t, pt(0, 1), pt(1, 0).Rotate(stdmath.Pi/2), 1e-6)
	assertVectorNear(t, pt(-2, 0), pt(2, 0).Rotate(stdmath.Pi), 1e-6)
	assertVectorNear(t, pt(3, 4), pt(3, 4).Rotate(0), 1e-6)

	assertVectorNear(t, pt(1, 0), UnitVector(0), 1e-6)
	assertVectorNear(t, pt(0, 1), UnitVector(stdmath.Pi/2), 1e-6)
}

func TestPathLength(t *testing.T) {
	assert.Equal(t, float32(0), PathLength(pt(5, 5), nil))
	assert.InDelta(t, 200, PathLength(pt(0, 0), []Vector{pt(100, 0), pt(100, 100)}), 1e-4)
}

func TestDistanceToPath(t *testing.T) {
	path := []Vector{pt(0, 0), pt(100, 0), pt(100, 0), pt(100, 100)}

	assert.InDelta(t, 10, DistanceToPath(pt(50, 10), path), 1e-4)
	assert.InDelta(t, 20, DistanceToPath(pt(120, 50), path), 1e-4)
	assert.InDelta(t, 5, DistanceToPath(pt(-3, -4), path), 1e-4)
	assert.InDelta(t, 5, DistanceToPath(pt(3, 4), path[:1]), 1e-4, "a path of one point is that point")
}

func TestCentroid(t *testing.T) {
	assert.Equal(t, Vector{}, Centroid(nil))
	assertVectorNear(t, pt(1, 1), Centroid([]Vector{pt(0, 0), pt(3, 0), pt(0, 3)}), 1e-6)
}

func TestClampLen(t *testing.T) {
	assert.Equal(t, pt(3, 4), pt(3, 4).ClampLen(5))
	assertVectorNear(t, pt(3, 4), pt(6, 8).ClampLen(5), 1e-5)
}
