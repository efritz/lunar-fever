// Package mathtest holds the assertions over vectors that the tests of several packages
// share.
package mathtest

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

// AssertVectorNear fails the test when either coordinate of the actual vector is further
// than delta from that of the expected one.
func AssertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}
