package physics

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
)

// Fixture is one convex polygon of a body. Its vertices are about the centroid of the body
// it is part of, which NewBody moves them to.
type Fixture struct {
	Vertices []math.Vector

	// body is the body the fixture is part of, which NewBody sets. A fixture belongs to
	// one body and is in no world space until it does.
	body *Body

	normals         []math.Vector
	density         float32
	restitution     float32
	staticFriction  float32
	dynamicFriction float32
}

func NewBasicFixture(x, y, w, h, density, restitution, staticFriction, dynamicFriction float32) Fixture {
	vertices := []math.Vector{
		{X: x - w, Y: y - h},
		{X: x + w, Y: y - h},
		{X: x - w, Y: y + h},
		{X: x + w, Y: y + h},
	}

	return NewFixture(vertices, density, restitution, staticFriction, dynamicFriction)
}

// NewOctagonFixture creates a regular octagon centered on (x, y) whose flat sides are
// axis-aligned and sit apothem units from the center. Its unrotated bound is the same
// as a box with half-extents equal to the apothem, but its reach varies far less as
// the body rotates.
func NewOctagonFixture(x, y, apothem, density, restitution, staticFriction, dynamicFriction float32) Fixture {
	a := apothem
	t := apothem * float32(stdmath.Tan(stdmath.Pi/8))

	vertices := []math.Vector{
		{X: x + a, Y: y - t},
		{X: x + a, Y: y + t},
		{X: x + t, Y: y + a},
		{X: x - t, Y: y + a},
		{X: x - a, Y: y + t},
		{X: x - a, Y: y - t},
		{X: x - t, Y: y - a},
		{X: x + t, Y: y - a},
	}

	return NewFixture(vertices, density, restitution, staticFriction, dynamicFriction)
}

func NewFixture(vertices []math.Vector, density, restitution, staticFriction, dynamicFriction float32) Fixture {
	sortByPolarAngle(vertices)

	var normals []math.Vector
	for i, v1 := range vertices {
		v2 := vertices[(i+1)%len(vertices)]
		normals = append(normals, v2.Sub(v1).Normalize().Orthogonalize())
	}

	return Fixture{
		Vertices:        vertices,
		normals:         normals,
		density:         density,
		restitution:     restitution,
		staticFriction:  staticFriction,
		dynamicFriction: dynamicFriction,
	}
}

// Body returns the body the fixture is part of, which is nil until it is given to NewBody.
func (f Fixture) Body() *Body {
	return f.body
}

// VertexInWorldSpace returns a vertex of the fixture where its body is and as it is turned.
func (f Fixture) VertexInWorldSpace(index int) math.Vector {
	return f.body.Rotation.Mul(f.Vertices[index]).Add(f.body.Position)
}

// NormalInWorldSpace returns the normal of the face that begins at a vertex, as the
// fixture's body is turned.
func (f Fixture) NormalInWorldSpace(index int) math.Vector {
	return f.body.Rotation.Mul(f.normals[index])
}

func sortByPolarAngle(vertices []math.Vector) {
	centroid := math.Centroid(vertices)

	polarAngleByVector := map[math.Vector]float32{}
	for _, v := range vertices {
		polarAngleByVector[v] = math.Atan232(v.Y-centroid.Y, v.X-centroid.X)
	}

	slices.SortFunc(vertices, func(a, b math.Vector) int {
		return math.Sign(polarAngleByVector[a] - polarAngleByVector[b])
	})
}
