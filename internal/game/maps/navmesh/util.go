package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

func nextVertexIndex(i, n int) int {
	return (i + 1) % n
}

func prevVertexIndex(i, n int) int {
	return (i - 1 + n) % n
}

// isAxisAlignedColinearLine returns true if all of the given vertices have
// either the same X or the same Y component.
func isAxisAlignedColinearLine(vs ...math.Vector) bool {
	sameX := true
	sameY := true

	for _, v := range vs {
		sameX = sameX && v.X == vs[0].X
		sameY = sameY && v.Y == vs[0].Y
	}

	return sameX || sameY
}

// box is the smallest axis-aligned rectangle that holds a set of points.
type box struct {
	minX, minY, maxX, maxY float32
}

// boxAround returns the box that holds the given points, of which there must be one.
func boxAround(vertices []math.Vector) box {
	b := box{vertices[0].X, vertices[0].Y, vertices[0].X, vertices[0].Y}
	for _, v := range vertices[1:] {
		b.minX, b.maxX = min(b.minX, v.X), max(b.maxX, v.X)
		b.minY, b.maxY = min(b.minY, v.Y), max(b.maxY, v.Y)
	}

	return b
}

// overlaps returns true if the two boxes share some area. Boxes that only touch do not.
func (b box) overlaps(other box) bool {
	return b.minX < other.maxX && other.minX < b.maxX && b.minY < other.maxY && other.minY < b.maxY
}

// touches returns true if the two boxes share at least a point.
func (b box) touches(other box) bool {
	return b.minX <= other.maxX && other.minX <= b.maxX && b.minY <= other.maxY && other.minY <= b.maxY
}
