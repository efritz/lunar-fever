package datastructures

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

func rect(minX, minY, maxX, maxY float32) math.Rect {
	return math.Rect{Min: math.Vector{X: minX, Y: minY}, Max: math.Vector{X: maxX, Y: maxY}}
}

// queried returns the keys that a query visits, sorted, and fails if one is visited twice.
func queried(t *testing.T, g *SpatialGrid[int], area math.Rect) []int {
	t.Helper()

	keys := []int{}
	g.Query(area, func(key int, bounds math.Rect) bool {
		assert.NotContains(t, keys, key, "a key is visited once")
		keys = append(keys, key)
		return true
	})
	slices.Sort(keys)

	return keys
}

func TestSpatialGridQuery(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(5, 5, 8, 8))     // in one cell
	g.Set(2, rect(8, 8, 32, 32))   // over sixteen cells
	g.Set(3, rect(60, 60, 70, 70)) // its edges are on the edges of cells
	g.Set(4, rect(95, 0, 99, 4))

	assert.Equal(t, 4, g.Len())
	assert.Equal(t, []int{1, 2}, queried(t, g, rect(0, 0, 9, 9)))
	assert.Equal(t, []int{2}, queried(t, g, rect(12, 12, 28, 28)), "the area is inside the rectangle")
	assert.Equal(t, []int{1, 2, 3, 4}, queried(t, g, rect(0, 0, 100, 100)))
	assert.Equal(t, []int{3}, queried(t, g, rect(70, 70, 80, 80)), "rectangles that touch at a corner touch")
	assert.Equal(t, []int{}, queried(t, g, rect(70.5, 70.5, 80, 80)))
	assert.Equal(t, []int{}, queried(t, g, rect(40, 0, 50, 50)), "the area shares a cell with 2 and does not touch it")
	assert.Equal(t, []int{}, queried(t, g, math.BoundsOf()), "an area that holds nothing touches nothing")
}

func TestSpatialGridSetMovesAKey(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(1, 1, 2, 2))

	// Within its cell.
	g.Set(1, rect(6, 6, 7, 7))
	assert.Equal(t, []int{}, queried(t, g, rect(0, 0, 3, 3)))
	assert.Equal(t, []int{1}, queried(t, g, rect(5, 5, 8, 8)))

	// To other cells.
	g.Set(1, rect(55, 55, 65, 65))
	assert.Equal(t, []int{}, queried(t, g, rect(0, 0, 9, 9)))
	assert.Equal(t, []int{1}, queried(t, g, rect(64, 64, 80, 80)))
	assert.Equal(t, 1, g.Len())

	bounds, ok := g.Bounds(1)
	assert.True(t, ok)
	assert.Equal(t, rect(55, 55, 65, 65), bounds)
}

func TestSpatialGridRemove(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(1, 1, 25, 25))
	g.Set(2, rect(1, 1, 25, 25))

	g.Remove(1)
	g.Remove(1)
	g.Remove(7)

	assert.Equal(t, []int{2}, queried(t, g, rect(0, 0, 100, 100)))
	assert.Equal(t, 1, g.Len())
	_, ok := g.Bounds(1)
	assert.False(t, ok)

	// The place of a key that was removed is used again.
	g.Set(3, rect(90, 90, 95, 95))
	assert.Equal(t, []int{2, 3}, queried(t, g, rect(0, 0, 100, 100)))
}

func TestSpatialGridOutsideItsArea(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(-50, -50, -40, -40))
	g.Set(2, rect(500, 20, 510, 30))
	g.Set(3, rect(-1e30, 45, 1e30, 46))
	g.Set(4, math.BoundsOf()) // holds nothing, so nothing touches it

	assert.Equal(t, []int{1}, queried(t, g, rect(-45, -45, -44, -44)))
	assert.Equal(t, []int{}, queried(t, g, rect(-5, -5, 5, 5)), "1 is listed in the corner cell and is not here")
	assert.Equal(t, []int{2, 3}, queried(t, g, rect(505, 0, 505, 100)))
	assert.Equal(t, []int{1, 2, 3}, queried(t, g, rect(-1e30, -1e30, 1e30, 1e30)))
	assert.Equal(t, 4, g.Len())

	g.Remove(4)
	g.Remove(3)
	assert.Equal(t, []int{1, 2}, queried(t, g, rect(-1e30, -1e30, 1e30, 1e30)))
}

func TestSpatialGridQueryStops(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	for key := range 10 {
		g.Set(key, rect(float32(key*10), 0, float32(key*10)+5, 5))
	}

	visited := 0
	g.Query(rect(0, 0, 100, 100), func(int, math.Rect) bool {
		visited++
		return visited < 3
	})
	assert.Equal(t, 3, visited)
}

func TestSpatialGridQueryRadius(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(48, 48, 52, 52)) // holds the center
	g.Set(2, rect(60, 50, 62, 52)) // 10 to the right
	g.Set(3, rect(58, 58, 60, 60)) // in the square around the circle, past its edge
	g.Set(4, rect(80, 80, 82, 82))

	keys := []int{}
	g.QueryRadius(math.Vector{X: 50, Y: 50}, 10, func(key int, _ math.Rect) bool {
		keys = append(keys, key)
		return true
	})
	slices.Sort(keys)
	assert.Equal(t, []int{1, 2}, keys)

	visited := 0
	g.QueryRadius(math.Vector{X: 50, Y: 50}, 100, func(int, math.Rect) bool {
		visited++
		return false
	})
	assert.Equal(t, 1, visited)
}

func TestSpatialGridMayNotChangeDuringAQuery(t *testing.T) {
	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	g.Set(1, rect(1, 1, 2, 2))

	assert.Panics(t, func() {
		g.Query(rect(0, 0, 100, 100), func(int, math.Rect) bool {
			g.Set(2, rect(1, 1, 2, 2))
			return true
		})
	})
	assert.Panics(t, func() {
		g.Query(rect(0, 0, 100, 100), func(int, math.Rect) bool {
			g.Remove(1)
			return true
		})
	})

	// A query that panicked is over, and one may be made from inside another.
	g.Set(2, rect(1, 1, 2, 2))
	g.Query(rect(0, 0, 100, 100), func(int, math.Rect) bool {
		assert.Equal(t, []int{1, 2}, queried(t, g, rect(0, 0, 100, 100)))
		return true
	})
	g.Remove(1)
}

func TestSpatialGridOfNoSize(t *testing.T) {
	assert.Panics(t, func() { NewSpatialGrid[int](rect(0, 0, 100, 100), 0) })

	// An area of no size is one cell, which everything is in.
	g := NewSpatialGrid[int](math.Rect{}, 10)
	g.Set(1, rect(5, 5, 8, 8))
	g.Set(2, rect(500, 500, 501, 501))
	assert.Equal(t, []int{2}, queried(t, g, rect(400, 400, 600, 600)))
}

// TestSpatialGridMatchesEveryRectangle moves rectangles about, in and out of the area, and
// checks each query against a test of every rectangle.
func TestSpatialGridMatchesEveryRectangle(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	randomRect := func() math.Rect {
		x := random.Float32()*140 - 20
		y := random.Float32()*140 - 20
		return rect(x, y, x+random.Float32()*30, y+random.Float32()*30)
	}

	g := NewSpatialGrid[int](rect(0, 0, 100, 100), 10)
	bounds := map[int]math.Rect{}

	for range 2000 {
		key := random.Intn(60)

		if random.Intn(4) == 0 {
			g.Remove(key)
			delete(bounds, key)
		} else {
			bounds[key] = randomRect()
			g.Set(key, bounds[key])
		}

		area := randomRect()
		expected := []int{}
		for key, bounds := range bounds {
			if bounds.Intersects(area) {
				expected = append(expected, key)
			}
		}
		slices.Sort(expected)

		assert.Equal(t, expected, queried(t, g, area))
		assert.Equal(t, len(bounds), g.Len())
	}
}
