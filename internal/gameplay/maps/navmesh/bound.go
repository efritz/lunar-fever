package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

// Bound is a polygon of the navigation mesh: an area of floor while the mesh is being built,
// and a triangle or the rectangle of a doorway once it is.
type Bound struct {
	// ID is the bound's node in the navigation graph. It means nothing while the mesh is
	// being built; Construct numbers the bounds that are left at the end.
	ID       int
	Vertices []math.Vector
}

func newBound(vertices ...math.Vector) Bound {
	return Bound{Vertices: vertices}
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
