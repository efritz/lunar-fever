package math

import (
	stdmath "math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertVector(t *testing.T, want, got Vector) {
	t.Helper()
	assert.InDelta(t, want.X, got.X, delta, "X")
	assert.InDelta(t, want.Y, got.Y, delta, "Y")
}

func TestVectorEqual(t *testing.T) {
	assert.True(t, Vector{1, 2}.Equal(Vector{1, 2}))
	assert.False(t, Vector{1, 2}.Equal(Vector{2, 1}))
	assert.False(t, Vector{1, 2}.Equal(Vector{1, 2.0001}))
	assert.True(t, Vector{}.Equal(Vector{}))
}

func TestVectorLen(t *testing.T) {
	tests := []struct {
		v    Vector
		want float32
	}{
		{Vector{}, 0},
		{Vector{3, 4}, 5},
		{Vector{-3, -4}, 5},
		{Vector{1, 0}, 1},
		{Vector{1, 1}, stdmath.Sqrt2},
	}
	for _, tt := range tests {
		assert.InDelta(t, tt.want, tt.v.Len(), delta, "%v.Len()", tt.v)
	}
}

func TestVectorNeg(t *testing.T) {
	assertVector(t, Vector{-1, 2}, Vector{1, -2}.Neg())
}

func TestVectorOrthogonalize(t *testing.T) {
	v := Vector{3, 4}
	o := v.Orthogonalize()
	assertVector(t, Vector{4, -3}, o)
	assert.InDelta(t, 0, v.Dot(o), delta)
	assert.InDelta(t, v.Len(), o.Len(), delta)
}

func TestVectorNormalize(t *testing.T) {
	assertVector(t, Vector{0.6, 0.8}, Vector{3, 4}.Normalize())
	assertVector(t, Vector{-1, 0}, Vector{-10, 0}.Normalize())
	assertVector(t, Vector{}, Vector{}.Normalize())

	n := Vector{-7, 2.5}.Normalize()
	assert.InDelta(t, 1, n.Len(), delta)
}

func TestVectorBinaryOps(t *testing.T) {
	a := Vector{2, 3}
	b := Vector{-4, 5}

	assert.InDelta(t, 7, a.Dot(b), delta)
	assert.InDelta(t, 22, a.Cross(b), delta)
	assert.InDelta(t, -22, b.Cross(a), delta)
	assert.InDelta(t, 0, a.Cross(a), delta)
	assertVector(t, Vector{-2, 8}, a.Add(b))
	assertVector(t, Vector{6, -2}, a.Sub(b))
	assertVector(t, Vector{-8, 15}, a.Mul(b))
}

func TestVectorScalarOps(t *testing.T) {
	v := Vector{2, -3}

	assertVector(t, Vector{6, 4}, v.CrossScalar(2))
	assertVector(t, Vector{4.5, -0.5}, v.Adds(2.5))
	assertVector(t, Vector{-0.5, -5.5}, v.Subs(2.5))
	assertVector(t, Vector{-4, 6}, v.Muls(-2))
	assertVector(t, Vector{1, -1.5}, v.Divs(2))
}

func TestVectorCrossScalarMatchesCross(t *testing.T) {
	// CrossScalar(n) is the 2D cross product of v with a vector of length n along z (v x n*z),
	// which is the vector w such that w.Cross(v) == n*|v|^2 and w is perpendicular to v.
	v := Vector{2, -3}
	w := v.CrossScalar(1.5)
	assert.InDelta(t, 0, v.Dot(w), delta)
	assert.InDelta(t, 1.5*v.Dot(v), v.Cross(w), delta)
}
