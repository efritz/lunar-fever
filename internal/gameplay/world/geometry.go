package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

func pointInAxisAlignedBound(point math.Vector, vertices []math.Vector) bool {
	minX, minY := vertices[0].X, vertices[0].Y
	maxX, maxY := minX, minY
	for _, v := range vertices {
		minX, minY = math.Min(minX, v.X), math.Min(minY, v.Y)
		maxX, maxY = math.Max(maxX, v.X), math.Max(maxY, v.Y)
	}

	return minX <= point.X && point.X <= maxX && minY <= point.Y && point.Y <= maxY
}

func pointToTriangleDistance(point, a, b, c math.Vector) float32 {
	if maps.PointInTriangle(a, b, c, point) {
		return 0
	}

	// Calculate distances to each edge
	edgeDist1 := pointToSegmentDistance(point, a, b)
	edgeDist2 := pointToSegmentDistance(point, b, c)
	edgeDist3 := pointToSegmentDistance(point, c, a)

	// Calculate distances to each vertex
	vertexDist1 := point.Sub(a).Len()
	vertexDist2 := point.Sub(b).Len()
	vertexDist3 := point.Sub(c).Len()

	// Return the smallest distance
	return math.Min(math.Min(edgeDist1, edgeDist2), math.Min(edgeDist3, math.Min(vertexDist1, math.Min(vertexDist2, vertexDist3))))
}

func closestPointOnTriangle(point, a, b, c math.Vector) math.Vector {
	if maps.PointInTriangle(a, b, c, point) {
		return point
	}

	closest := closestPointOnSegment(point, a, b)
	for _, candidate := range []math.Vector{closestPointOnSegment(point, b, c), closestPointOnSegment(point, c, a)} {
		if point.Sub(candidate).Len() < point.Sub(closest).Len() {
			closest = candidate
		}
	}

	return closest
}

func normalizeAngle(a float32) float32 {
	for a <= 0 {
		a += 2 * float32(stdmath.Pi)
	}
	for a > 2*float32(stdmath.Pi) {
		a -= 2 * float32(stdmath.Pi)
	}
	return a
}

func shortestAngleDiff(from, to float32) float32 {
	diff := normalizeAngle(to) - normalizeAngle(from)

	if diff > float32(stdmath.Pi) {
		diff -= 2 * float32(stdmath.Pi)
	} else if diff < -float32(stdmath.Pi) {
		diff += 2 * float32(stdmath.Pi)
	}

	return diff
}

func pointToSegmentDistance(p, a, b math.Vector) float32 {
	return p.Sub(closestPointOnSegment(p, a, b)).Len()
}

func closestPointOnSegment(p, a, b math.Vector) math.Vector {
	ab := b.Sub(a)
	ap := p.Sub(a)

	// Project p onto ab, but limit to [0,1] to stay on the segment
	t := ap.Dot(ab) / ab.Dot(ab)
	t = math.Max(0, math.Min(1, t))

	return a.Add(ab.Muls(t))
}
