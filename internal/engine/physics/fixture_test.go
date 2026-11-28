package physics

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBasicFixtureVerticesAndNormals(t *testing.T) {
	fixture := NewBasicFixture(1, 2, 3, 4, 1, 0, 0, 0)

	// Vertices are sorted by polar angle around the centroid (y down), starting top-left.
	assert.Equal(t, []math.Vector{
		{X: -2, Y: -2},
		{X: 4, Y: -2},
		{X: 4, Y: 6},
		{X: -2, Y: 6},
	}, fixture.Vertices)

	// Each normal belongs to the edge starting at the same index and points outward.
	assert.Equal(t, []math.Vector{
		{X: 0, Y: -1},
		{X: 1, Y: 0},
		{X: 0, Y: 1},
		{X: -1, Y: 0},
	}, fixture.normals)
}

func TestNewFixtureSortsVerticesByPolarAngle(t *testing.T) {
	vertices := []math.Vector{
		{X: -1, Y: 1},
		{X: 1, Y: -1},
		{X: -1, Y: -1},
		{X: 1, Y: 1},
	}

	fixture := NewFixture(vertices, 2, 0.1, 0.2, 0.3)
	assert.Equal(t, []math.Vector{
		{X: -1, Y: -1},
		{X: 1, Y: -1},
		{X: 1, Y: 1},
		{X: -1, Y: 1},
	}, fixture.Vertices)
	assert.Equal(t, float32(2), fixture.density)
	assert.Equal(t, float32(0.1), fixture.restitution)
	assert.Equal(t, float32(0.2), fixture.staticFriction)
	assert.Equal(t, float32(0.3), fixture.dynamicFriction)
}

func TestFixtureNormalsAreOutwardUnitEdgeNormals(t *testing.T) {
	triangle := NewFixture([]math.Vector{{X: 0, Y: -2}, {X: 2, Y: 2}, {X: -2, Y: 2}}, 1, 0, 0, 0)

	for name, fixture := range map[string]Fixture{
		"box":      NewBasicFixture(5, -3, 2, 1, 1, 0, 0, 0),
		"octagon":  NewOctagonFixture(5, -3, 10, 1, 0, 0, 0),
		"triangle": triangle,
	} {
		t.Run(name, func(t *testing.T) {
			require.Len(t, fixture.normals, len(fixture.Vertices))
			c := centroid(fixture.Vertices)

			for i, n := range fixture.normals {
				v1 := fixture.Vertices[i]
				v2 := fixture.Vertices[(i+1)%len(fixture.Vertices)]

				assert.InDelta(t, 1, n.Len(), delta, "normal %d is not unit length", i)
				assert.InDelta(t, 0, n.Dot(v2.Sub(v1)), delta, "normal %d is not perpendicular to its edge", i)
				assert.Greater(t, n.Dot(v1.Sub(c)), float32(0), "normal %d does not point outward", i)
			}
		})
	}
}

func TestNewOctagonFixture(t *testing.T) {
	apothem := float32(10)
	fixture := NewOctagonFixture(3, 4, apothem, 1, 0, 0, 0)
	require.Len(t, fixture.Vertices, 8)

	center := math.Vector{X: 3, Y: 4}
	circumradius := apothem / float32(stdmath.Cos(stdmath.Pi/8))

	minX, minY := float32(stdmath.MaxFloat32), float32(stdmath.MaxFloat32)
	maxX, maxY := -minX, -minY
	for _, v := range fixture.Vertices {
		assert.InDelta(t, circumradius, v.Sub(center).Len(), delta)
		minX, maxX = math.Min(minX, v.X), math.Max(maxX, v.X)
		minY, maxY = math.Min(minY, v.Y), math.Max(maxY, v.Y)
	}

	// The unrotated bound matches a box with half-extents equal to the apothem.
	assert.InDelta(t, 3-apothem, minX, delta)
	assert.InDelta(t, 3+apothem, maxX, delta)
	assert.InDelta(t, 4-apothem, minY, delta)
	assert.InDelta(t, 4+apothem, maxY, delta)

	// Every side sits one apothem from the center.
	for i, n := range fixture.normals {
		assert.InDelta(t, apothem, n.Dot(fixture.Vertices[i].Sub(center)), delta)
	}
}

func TestFixtureWorldSpace(t *testing.T) {
	body := newBox(10, 20, 2, 1, 1)

	t.Run("unrotated", func(t *testing.T) {
		assertVectorInDelta(t, math.Vector{X: 8, Y: 19}, body.Fixtures[0].VertexInWorldSpace(body, 0))
		assertVectorInDelta(t, math.Vector{X: 12, Y: 21}, body.Fixtures[0].VertexInWorldSpace(body, 2))
		assertVectorInDelta(t, math.Vector{X: 1, Y: 0}, body.Fixtures[0].NormalInWorldSpace(body, 1))
	})

	t.Run("rotated a quarter turn", func(t *testing.T) {
		body.SetOrient(stdmath.Pi / 2)

		// The rotation maps (x, y) to (-y, x).
		assertVectorInDelta(t, math.Vector{X: 11, Y: 18}, body.Fixtures[0].VertexInWorldSpace(body, 0))
		assertVectorInDelta(t, math.Vector{X: 9, Y: 22}, body.Fixtures[0].VertexInWorldSpace(body, 2))
		assertVectorInDelta(t, math.Vector{X: 0, Y: 1}, body.Fixtures[0].NormalInWorldSpace(body, 1))
		assertVectorInDelta(t, math.Vector{X: 1, Y: 0}, body.Fixtures[0].NormalInWorldSpace(body, 0))
	})
}

func TestCentroid(t *testing.T) {
	assert.Equal(t, math.Vector{X: 1, Y: 2}, centroid([]math.Vector{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 4}, {X: 0, Y: 4}}))
}
