package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

type Bound struct {
	ID       int
	Vertices []math.Vector
}

var boundID = 0

func newBound(vertices ...math.Vector) Bound {
	boundID++ //nolint:package_state // only tells bounds apart while one mesh is built; NewBase renumbers them from zero

	return Bound{
		ID:       boundID,
		Vertices: vertices,
	}
}

// DistanceTo returns how far a point is from a triangle of the mesh, which is zero for a
// point on it.
func (b Bound) DistanceTo(point math.Vector) float32 {
	return math.PointToTriangleDistance(point, b.Vertices[0], b.Vertices[1], b.Vertices[2])
}

// ClosestPoint returns the point of a triangle of the mesh closest to the given point.
func (b Bound) ClosestPoint(point math.Vector) math.Vector {
	return math.ClosestPointOnTriangle(point, b.Vertices[0], b.Vertices[1], b.Vertices[2])
}

// Edge is a segment between two points: a side of a bound, or where two bounds touch.
type Edge struct {
	From math.Vector
	To   math.Vector
}

// Middle returns the point halfway along the edge.
func (e Edge) Middle() math.Vector {
	return e.From.Add(e.To).Divs(2)
}

func newEdge(from, to math.Vector) Edge {
	return Edge{
		From: from,
		To:   to,
	}
}
