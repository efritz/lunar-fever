package math

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBoundsOf(t *testing.T) {
	r := BoundsOf(pt(3, -1), pt(-2, 4), pt(0, 0))

	assert.Equal(t, Rect{Min: pt(-2, -1), Max: pt(3, 4)}, r)
	assert.Equal(t, float32(5), r.Width())
	assert.Equal(t, float32(5), r.Height())
	assert.Equal(t, pt(0.5, 1.5), r.Center())
	assert.Equal(t, r, BoundsOf().Including(pt(3, -1)).Including(pt(-2, 4)), "points may be added one at a time")
}

func TestBoundsOfNothing(t *testing.T) {
	empty := BoundsOf()

	assert.False(t, empty.Contains(pt(0, 0)))
	assert.False(t, empty.Intersects(Rect{Min: pt(-1000, -1000), Max: pt(1000, 1000)}))
	assert.False(t, empty.Intersects(empty))
}

func TestRectContains(t *testing.T) {
	r := Rect{Min: pt(0, 0), Max: pt(10, 10)}

	assert.True(t, r.Contains(pt(5, 5)))
	assert.True(t, r.Contains(pt(0, 10)), "corners are inside")
	assert.True(t, r.Contains(pt(10, 3)), "edges are inside")
	assert.False(t, r.Contains(pt(-1, 5)))
	assert.False(t, r.Contains(pt(5, 11)))
}

func TestRectIntersects(t *testing.T) {
	r := Rect{Min: pt(0, 0), Max: pt(2, 2)}

	tests := []struct {
		name     string
		other    Rect
		expected bool
	}{
		{"same", r, true},
		{"overlapping", Rect{Min: pt(1, 1), Max: pt(3, 3)}, true},
		{"inside", Rect{Min: pt(0.5, 0.5), Max: pt(1, 1)}, true},
		{"touching an edge", Rect{Min: pt(2, 0), Max: pt(4, 2)}, true},
		{"touching a corner", Rect{Min: pt(2, 2), Max: pt(3, 3)}, true},
		{"around", Rect{Min: pt(-5, -5), Max: pt(5, 5)}, true},
		{"to the right", Rect{Min: pt(2.1, 0), Max: pt(4, 2)}, false},
		{"above", Rect{Min: pt(0, -3), Max: pt(2, -0.1)}, false},
		{"past a corner", Rect{Min: pt(3, 3), Max: pt(4, 4)}, false},
		{"below", Rect{Min: pt(0, 3), Max: pt(2, 5)}, false},
		{"beside and overlapping in y only", Rect{Min: pt(-5, 0), Max: pt(-1, 2)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, r.Intersects(tt.other))
			assert.Equal(t, tt.expected, tt.other.Intersects(r))
		})
	}
}

func TestRectDistanceTo(t *testing.T) {
	r := Rect{Min: pt(0, 0), Max: pt(10, 10)}

	assert.Equal(t, float32(0), r.DistanceTo(pt(5, 5)))
	assert.Equal(t, float32(0), r.DistanceTo(pt(10, 10)))
	assert.Equal(t, float32(4), r.DistanceTo(pt(14, 5)), "beside it, straight across")
	assert.Equal(t, float32(2), r.DistanceTo(pt(5, -2)))
	assert.Equal(t, float32(5), r.DistanceTo(pt(13, 14)), "past a corner, to the corner")
}

func TestRectTranslate(t *testing.T) {
	assert.Equal(t, Rect{Min: pt(1, -2), Max: pt(11, 8)}, Rect{Min: pt(0, 0), Max: pt(10, 10)}.Translate(pt(1, -2)))
}

func TestRectIntersectsSegment(t *testing.T) {
	r := Rect{Min: pt(0, 0), Max: pt(10, 10)}

	assert.True(t, r.IntersectsSegment(pt(-5, 5), pt(15, 5)), "straight through")
	assert.True(t, r.IntersectsSegment(pt(5, 5), pt(20, 20)), "one end inside")
	assert.True(t, r.IntersectsSegment(pt(-5, 5), pt(5, -5)), "across a corner")
	assert.False(t, r.IntersectsSegment(pt(-5, 11), pt(15, 11)), "parallel, outside")
	assert.False(t, r.IntersectsSegment(pt(-5, 8), pt(8, 21)), "passes the corner")
	assert.False(t, r.IntersectsSegment(pt(-5, 5), pt(-1, 5)), "stops short")
	assert.True(t, r.IntersectsSegment(pt(5, 5), pt(5, 5)), "a point inside")
}
