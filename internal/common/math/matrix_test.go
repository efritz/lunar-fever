package math

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func assertMatrix(t *testing.T, want, got Matrix4f32) {
	t.Helper()
	w := want.IntoBuffer(nil)
	g := got.IntoBuffer(nil)
	require.Len(t, g, 16)
	for i := range w {
		assert.InDelta(t, w[i], g[i], delta, "element %d", i)
	}
}

func sampleMatrix() Matrix4f32 {
	return Matrix4f32{
		1, 2, 3, 4,
		5, 6, 7, 8,
		9, 10, 11, 12,
		13, 14, 15, 16,
	}
}

func TestMatrix32Mul(t *testing.T) {
	m := Matrix32{M00: 1, M01: 2, M10: 3, M11: 4}
	assertVector(t, Vector{17, 39}, m.Mul(Vector{5, 6}))

	identity := Matrix32{M00: 1, M11: 1}
	assertVector(t, Vector{5, 6}, identity.Mul(Vector{5, 6}))

	// Rotation by 90 degrees.
	rotation := Matrix32{M00: 0, M01: -1, M10: 1, M11: 0}
	assertVector(t, Vector{0, 1}, rotation.Mul(Vector{1, 0}))
}

func TestIntoBuffer(t *testing.T) {
	buf := sampleMatrix().IntoBuffer([]float32{-1})
	assert.Equal(t, []float32{-1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, buf)
}

func TestTranspose(t *testing.T) {
	m := sampleMatrix()
	assertMatrix(t, Matrix4f32{
		1, 5, 9, 13,
		2, 6, 10, 14,
		3, 7, 11, 15,
		4, 8, 12, 16,
	}, m.Transpose())
	assertMatrix(t, m, m.Transpose().Transpose())
	assertMatrix(t, IdentityMatrix, IdentityMatrix.Transpose())
}

func TestMultiplyIdentity(t *testing.T) {
	m := sampleMatrix()
	assertMatrix(t, m, m.Multiply(IdentityMatrix))
	assertMatrix(t, m, IdentityMatrix.Multiply(m))
}

func TestMultiply(t *testing.T) {
	// Fields are laid out column-major (Mcr), so left.Multiply(right) is the
	// conventional product left*right of the matrices they represent.
	columnMajor := func(rows [4][4]float32) Matrix4f32 {
		return Matrix4f32{
			rows[0][0], rows[1][0], rows[2][0], rows[3][0],
			rows[0][1], rows[1][1], rows[2][1], rows[3][1],
			rows[0][2], rows[1][2], rows[2][2], rows[3][2],
			rows[0][3], rows[1][3], rows[2][3], rows[3][3],
		}
	}
	a := [4][4]float32{{1, 2, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {3, 0, 0, 1}}
	b := [4][4]float32{{2, 0, 0, 1}, {0, 3, 0, 0}, {1, 0, 1, 0}, {0, 0, 0, 1}}

	var product [4][4]float32
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < 4; k++ {
				product[i][j] += a[i][k] * b[k][j]
			}
		}
	}

	assertMatrix(t, columnMajor(product), columnMajor(a).Multiply(columnMajor(b)))
}

func TestTranslate(t *testing.T) {
	translated := IdentityMatrix.Translate(3, -4)
	assertMatrix(t, Matrix4f32{
		M00: 1, M11: 1, M22: 1, M33: 1,
		M30: 3, M31: -4,
	}, translated)

	// Translating is post-multiplying by a translation matrix.
	m := sampleMatrix()
	assertMatrix(t, m.Multiply(translated), m.Translate(3, -4))

	// Translations compose.
	assertMatrix(t, IdentityMatrix.Translate(4, -2), IdentityMatrix.Translate(3, -4).Translate(1, 2))
}

func TestScale(t *testing.T) {
	scaled := IdentityMatrix.Scale(2, 3, 4)
	assertMatrix(t, Matrix4f32{M00: 2, M11: 3, M22: 4, M33: 1}, scaled)

	// Scaling is post-multiplying by a scale matrix.
	m := sampleMatrix()
	assertMatrix(t, m.Multiply(scaled), m.Scale(2, 3, 4))
}

func TestOrthoMatrix(t *testing.T) {
	// The ortho matrix is laid out row-major (translation in M03, M13, M23).
	m := OrthoMatrix(0, 800, 0, 600, 1, -1)
	apply := func(x, y, z float32) (float32, float32, float32) {
		return m.M00*x + m.M01*y + m.M02*z + m.M03,
			m.M10*x + m.M11*y + m.M12*z + m.M13,
			m.M20*x + m.M21*y + m.M22*z + m.M23
	}

	tests := []struct {
		x, y, z    float32
		wx, wy, wz float32
	}{
		{0, 0, 0, -1, 1, 0},
		{800, 600, 0, 1, -1, 0},
		{400, 300, 0, 0, 0, 0},
		{800, 0, 0, 1, 1, 0},
	}
	for _, tt := range tests {
		x, y, z := apply(tt.x, tt.y, tt.z)
		assert.InDelta(t, tt.wx, x, delta, "x for (%v, %v)", tt.x, tt.y)
		assert.InDelta(t, tt.wy, y, delta, "y for (%v, %v)", tt.x, tt.y)
		assert.InDelta(t, tt.wz, z, delta, "z for (%v, %v)", tt.x, tt.y)
	}
	assert.InDelta(t, 1, m.M33, delta)

	// Depth maps -near to -1 and -far to +1 as with glOrtho.
	n := OrthoMatrix(0, 1, 0, 1, 2, 10)
	assert.InDelta(t, -1, n.M22*-2+n.M23, delta)
	assert.InDelta(t, 1, n.M22*-10+n.M23, delta)
}
