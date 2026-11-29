package math

import (
	"cmp"
	"math"
)

func Abs32(v float32) float32 {
	return float32(math.Abs(float64(v)))
}

func Sqrt32(v float32) float32 {
	return float32(math.Sqrt(float64(v)))
}

func Pow32(x, y float32) float32 {
	return float32(math.Pow(float64(x), float64(y)))
}

func Sin32(v float32) float32 {
	return float32(math.Sin(float64(v)))
}

func Cos32(v float32) float32 {
	return float32(math.Cos(float64(v)))
}

func Atan232(y, x float32) float32 {
	return float32(math.Atan2(float64(y), float64(x)))
}

const epsilon = float32(0.0001)

func Equal(a, b float32) bool {
	return Abs32(a-b) <= epsilon
}

func Sign(v float32) int {
	if v == 0 {
		return 0
	}

	if v < 0 {
		return -1
	}

	return +1
}

// Clamp returns v, or the nearer of the two bounds if it lies outside them.
func Clamp[E cmp.Ordered](v, lo, hi E) E {
	return min(max(v, lo), hi)
}

// NextMultiple returns the smallest multiple of scale that is not less than v.
func NextMultiple(v int, scale int) int {
	if remainder := v % scale; remainder > 0 {
		return v - remainder + scale
	} else {
		return v - remainder
	}
}

// PrevMultiple returns the largest multiple of scale that is not greater than v.
func PrevMultiple(v int, scale int) int {
	if remainder := v % scale; remainder < 0 {
		return v - remainder - scale
	} else {
		return v - remainder
	}
}
