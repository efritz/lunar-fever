package math

import (
	stdmath "math"
	"testing"

	"github.com/stretchr/testify/assert"
)

const delta = 1e-5

func TestFloatHelpers(t *testing.T) {
	assert.InDelta(t, 3, Abs32(-3), delta)
	assert.InDelta(t, 3, Abs32(3), delta)
	assert.InDelta(t, 0, Abs32(0), delta)
	assert.InDelta(t, 3, Sqrt32(9), delta)
	assert.InDelta(t, stdmath.Sqrt2, Sqrt32(2), delta)
	assert.True(t, stdmath.IsNaN(float64(Sqrt32(-1))))
	assert.InDelta(t, 8, Pow32(2, 3), delta)
	assert.InDelta(t, 0.5, Pow32(4, -0.5), delta)
	assert.InDelta(t, 1, Pow32(7, 0), delta)
	assert.InDelta(t, 0, Sin32(0), delta)
	assert.InDelta(t, 1, Sin32(stdmath.Pi/2), delta)
	assert.InDelta(t, 1, Cos32(0), delta)
	assert.InDelta(t, -1, Cos32(stdmath.Pi), delta)
	assert.InDelta(t, stdmath.Pi/4, Atan232(1, 1), delta)
	assert.InDelta(t, stdmath.Pi/2, Atan232(1, 0), delta)
	assert.InDelta(t, -stdmath.Pi/2, Atan232(-1, 0), delta)
	assert.InDelta(t, stdmath.Pi, Atan232(0, -1), delta)
}

func TestEqual(t *testing.T) {
	tests := []struct {
		a, b float32
		want bool
	}{
		{1, 1, true},
		{1, 1.00005, true},
		{1.00005, 1, true},
		{1, 1.001, false},
		{-1, 1, false},
		{0, -0.00001, true},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Equal(tt.a, tt.b), "Equal(%v, %v)", tt.a, tt.b)
	}
}

func TestSign(t *testing.T) {
	tests := []struct {
		v    float32
		want int
	}{
		{0, 0},
		{float32(stdmath.Copysign(0, -1)), 0},
		{0.0001, 1},
		{42, 1},
		{-0.0001, -1},
		{-42, -1},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Sign(tt.v), "Sign(%v)", tt.v)
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name      string
		v         float32
		wantValue float32
	}{
		{"inside", 5, 5},
		{"below", -1, 0},
		{"above", 11, 10},
		{"just inside min", 0.001, 0.001},
		{"just inside max", 9.999, 9.999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.wantValue, Clamp[float32](tt.v, 0, 10), delta)
		})
	}

	// Values on the boundary come back unchanged.
	assert.Equal(t, int64(0), Clamp[int64](0, 0, 10))
	assert.Equal(t, int64(10), Clamp[int64](10, 0, 10))
	assert.Equal(t, 3, Clamp(7, 0, 3), "integers too")
}

func TestNextMultiple(t *testing.T) {
	tests := []struct {
		v, scale, want int
	}{
		{0, 64, 0},
		{1, 64, 64},
		{63, 64, 64},
		{64, 64, 64},
		{65, 64, 128},
		{128, 64, 128},
		{-1, 64, 0},
		{-63, 64, 0},
		{-64, 64, -64},
		{-65, 64, -64},
		{-128, 64, -128},
		{7, 1, 7},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, NextMultiple(tt.v, tt.scale), "NextMultiple(%d, %d)", tt.v, tt.scale)
	}
}

func TestPrevMultiple(t *testing.T) {
	tests := []struct {
		v, scale, want int
	}{
		{0, 64, 0},
		{1, 64, 0},
		{63, 64, 0},
		{64, 64, 64},
		{65, 64, 64},
		{127, 64, 64},
		{128, 64, 128},
		{-1, 64, -64},
		{-63, 64, -64},
		{-64, 64, -64},
		{-65, 64, -128},
		{-128, 64, -128},
		{7, 1, 7},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, PrevMultiple(tt.v, tt.scale), "PrevMultiple(%d, %d)", tt.v, tt.scale)
	}
}
