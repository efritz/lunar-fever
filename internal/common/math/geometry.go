package math

import stdmath "math"

// ClosestPointOnSegment returns the point of the segment from a to b closest to p.
func ClosestPointOnSegment(p, a, b Vector) Vector {
	ab := b.Sub(a)
	ap := p.Sub(a)

	// A segment of no length is its one point, and has no direction to project onto
	if ab.Dot(ab) == 0 {
		return a
	}

	// Project p onto ab, but limit to [0,1] to stay on the segment
	t := ap.Dot(ab) / ab.Dot(ab)
	t = max(0, min(1, t))

	return a.Add(ab.Muls(t))
}

// PointToSegmentDistance returns how far p is from the segment from a to b.
func PointToSegmentDistance(p, a, b Vector) float32 {
	return p.Sub(ClosestPointOnSegment(p, a, b)).Len()
}

// PointInTriangle returns true if p is inside the triangle a, b, c.
func PointInTriangle(a, b, c, p Vector) bool {
	v0 := c.Sub(a)
	v1 := b.Sub(a)
	v2 := p.Sub(a)

	dot00 := v0.Dot(v0)
	dot01 := v0.Dot(v1)
	dot02 := v0.Dot(v2)
	dot11 := v1.Dot(v1)
	dot12 := v1.Dot(v2)

	denom := (dot00*dot11 - dot01*dot01)
	u := (dot11*dot02 - dot01*dot12) / denom
	v := (dot00*dot12 - dot01*dot02) / denom

	return (u >= 0) && (v >= 0) && (u+v < 1)
}

// PointToTriangleDistance returns how far a point is from a triangle, which is zero for a
// point inside it.
func PointToTriangleDistance(point, a, b, c Vector) float32 {
	if PointInTriangle(a, b, c, point) {
		return 0
	}

	// Calculate distances to each edge
	edgeDist1 := PointToSegmentDistance(point, a, b)
	edgeDist2 := PointToSegmentDistance(point, b, c)
	edgeDist3 := PointToSegmentDistance(point, c, a)

	// Calculate distances to each vertex
	vertexDist1 := point.Sub(a).Len()
	vertexDist2 := point.Sub(b).Len()
	vertexDist3 := point.Sub(c).Len()

	// Return the smallest distance
	return min(min(edgeDist1, edgeDist2), min(edgeDist3, min(vertexDist1, min(vertexDist2, vertexDist3))))
}

// ClosestPointOnTriangle returns the point of a triangle closest to the given point, which is
// the point itself if it is inside.
func ClosestPointOnTriangle(point, a, b, c Vector) Vector {
	if PointInTriangle(a, b, c, point) {
		return point
	}

	closest := ClosestPointOnSegment(point, a, b)
	for _, candidate := range []Vector{ClosestPointOnSegment(point, b, c), ClosestPointOnSegment(point, c, a)} {
		if point.Sub(candidate).Len() < point.Sub(closest).Len() {
			closest = candidate
		}
	}

	return closest
}

// NormalizeAngle returns the angle in (0, 2π] that points the same way as a.
func NormalizeAngle(a float32) float32 {
	for a <= 0 {
		a += 2 * float32(stdmath.Pi)
	}
	for a > 2*float32(stdmath.Pi) {
		a -= 2 * float32(stdmath.Pi)
	}
	return a
}

// ShortestAngleDiff returns the turn in [-π, π] that takes one angle to another the short way
// around.
func ShortestAngleDiff(from, to float32) float32 {
	diff := NormalizeAngle(to) - NormalizeAngle(from)

	if diff > float32(stdmath.Pi) {
		diff -= 2 * float32(stdmath.Pi)
	} else if diff < -float32(stdmath.Pi) {
		diff += 2 * float32(stdmath.Pi)
	}

	return diff
}

// Centroid returns the average of some points, or the origin if there are none.
func Centroid(points []Vector) Vector {
	if len(points) == 0 {
		return Vector{}
	}

	sum := Vector{}
	for _, point := range points {
		sum = sum.Add(point)
	}

	return sum.Divs(float32(len(points)))
}
