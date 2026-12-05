package math

import "math"

// Rect is a rectangle whose sides lie along the axes, from its corner of least x and y to
// its corner of greatest. Its edges are part of it.
type Rect struct {
	Min Vector
	Max Vector
}

// BoundsOf returns the smallest rectangle that holds every one of the points. The bounds of
// no points hold nothing, and touch nothing.
func BoundsOf(points ...Vector) Rect {
	r := Rect{
		Min: Vector{X: math.MaxFloat32, Y: math.MaxFloat32},
		Max: Vector{X: -math.MaxFloat32, Y: -math.MaxFloat32},
	}
	for _, point := range points {
		r = r.Including(point)
	}

	return r
}

// Including returns the rectangle grown as far as it takes to hold a point. Something that
// has its points one at a time starts from BoundsOf() and adds each.
func (r Rect) Including(point Vector) Rect {
	return Rect{
		Min: Vector{X: min(r.Min.X, point.X), Y: min(r.Min.Y, point.Y)},
		Max: Vector{X: max(r.Max.X, point.X), Y: max(r.Max.Y, point.Y)},
	}
}

func (r Rect) Width() float32  { return r.Max.X - r.Min.X }
func (r Rect) Height() float32 { return r.Max.Y - r.Min.Y }

// Center returns the point in the middle of the rectangle.
func (r Rect) Center() Vector {
	return Vector{X: r.Min.X + r.Width()/2, Y: r.Min.Y + r.Height()/2}
}

// Translate returns the rectangle moved by an offset.
func (r Rect) Translate(offset Vector) Rect {
	return Rect{Min: r.Min.Add(offset), Max: r.Max.Add(offset)}
}

// Contains returns true if a point is in the rectangle or on its edge.
func (r Rect) Contains(point Vector) bool {
	return r.Min.X <= point.X && point.X <= r.Max.X && r.Min.Y <= point.Y && point.Y <= r.Max.Y
}

// Intersects returns true if two rectangles overlap or touch.
func (r Rect) Intersects(other Rect) bool {
	return r.Min.X <= other.Max.X && other.Min.X <= r.Max.X && r.Min.Y <= other.Max.Y && other.Min.Y <= r.Max.Y
}

// DistanceTo returns how far a point is from the rectangle, which is zero for a point in it.
func (r Rect) DistanceTo(point Vector) float32 {
	return Vector{
		X: max(0, r.Min.X-point.X, point.X-r.Max.X),
		Y: max(0, r.Min.Y-point.Y, point.Y-r.Max.Y),
	}.Len()
}

// IntersectsSegment returns true if the segment from a to b touches the rectangle, which it
// does if either end is in it or the segment crosses it.
func (r Rect) IntersectsSegment(a, b Vector) bool {
	tMin, tMax := float32(0), float32(1)

	for _, axis := range [2]struct{ from, to, low, high float32 }{
		{a.X, b.X, r.Min.X, r.Max.X},
		{a.Y, b.Y, r.Min.Y, r.Max.Y},
	} {
		delta := axis.to - axis.from
		if delta == 0 {
			// Parallel to the slab: inside it all along or never
			if axis.from < axis.low || axis.from > axis.high {
				return false
			}

			continue
		}

		t1, t2 := (axis.low-axis.from)/delta, (axis.high-axis.from)/delta
		if t1 > t2 {
			t1, t2 = t2, t1
		}

		tMin, tMax = max(tMin, t1), min(tMax, t2)
		if tMin > tMax {
			return false
		}
	}

	return true
}
