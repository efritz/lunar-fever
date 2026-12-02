package datastructures

import (
	stdmath "math"
	"math/rand"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withinOfAll returns the points within a distance of a place, found by measuring them all.
func withinOfAll(points []math.Vector, center math.Vector, distance float32) []int32 {
	within := []int32{}
	for i, point := range points {
		if point.Sub(center).Len() <= distance {
			within = append(within, int32(i))
		}
	}

	return within
}

func TestPointGridNearHoldsEveryPointWithinTheDistance(t *testing.T) {
	random := rand.New(rand.NewSource(3))
	g := NewPointGrid(64)

	for round := range 200 {
		spread := []float32{10, 300, 3000, 50000}[round%4]
		points := make([]math.Vector, random.Intn(80))
		for i := range points {
			points[i] = math.Vector{X: (random.Float32()*2 - 1) * spread, Y: (random.Float32()*2 - 1) * spread}
		}
		if len(points) > 0 && round%5 == 0 {
			// One carried far from the rest, and two in the same place.
			points[0] = math.Vector{X: 1e7, Y: -1e7}
			points[len(points)-1] = points[len(points)/2]
		}

		g.Fill(points)

		for range 50 {
			center := math.Vector{X: (random.Float32()*2 - 1) * spread * 1.5, Y: (random.Float32()*2 - 1) * spread * 1.5}
			distance := random.Float32() * spread

			near := g.Near(center, distance, nil)
			sorted := slices.Clone(near)
			slices.Sort(sorted)
			require.Equal(t, slices.Compact(slices.Clone(sorted)), sorted, "a point is given once")

			for _, i := range withinOfAll(points, center, distance) {
				require.Contains(t, near, i, "point %v is within %v of %v", points[i], distance, center)
			}
		}

		// A distance that reaches everything gives everything.
		all := g.Near(math.Vector{}, float32(stdmath.Inf(1)), nil)
		require.Len(t, all, len(points))
	}
}

func TestPointGridNearLeavesOutPointsFarFromThePlace(t *testing.T) {
	g := NewPointGrid(10)
	g.Fill([]math.Vector{{X: 5, Y: 5}, {X: 95, Y: 5}, {X: 5, Y: 95}, {X: 95, Y: 95}, {X: 50, Y: 50}})

	assert.Equal(t, []int32{0}, g.Near(math.Vector{X: 0, Y: 0}, 8, nil))
	assert.Equal(t, []int32{4}, g.Near(math.Vector{X: 52, Y: 48}, 5, nil))
	assert.Empty(t, g.Near(math.Vector{X: 50, Y: 20}, 5, nil))

	// What is found is appended to what the slice held.
	assert.Equal(t, []int32{7, 3}, g.Near(math.Vector{X: 99, Y: 99}, 5, []int32{7}))
}

func TestPointGridNearGivesThePointsOfACellInTheOrderTheyWereFilled(t *testing.T) {
	g := NewPointGrid(100)
	g.Fill([]math.Vector{{X: 3, Y: 1}, {X: 250, Y: 1}, {X: 1, Y: 2}, {X: 2, Y: 3}, {X: 260, Y: 1}})

	assert.Equal(t, []int32{0, 2, 3}, g.Near(math.Vector{X: 2, Y: 2}, 5, nil))
	assert.Equal(t, []int32{0, 2, 3, 1, 4}, g.Near(math.Vector{X: 100, Y: 0}, 200, nil))
}

func TestPointGridOfNoPoints(t *testing.T) {
	g := NewPointGrid(10)
	assert.Empty(t, g.Near(math.Vector{X: 5, Y: 5}, 100, nil), "before it is filled")

	g.Fill([]math.Vector{{X: 5, Y: 5}})
	assert.Equal(t, []int32{0}, g.Near(math.Vector{X: 5, Y: 5}, 1, nil))

	g.Fill(nil)
	assert.Empty(t, g.Near(math.Vector{X: 5, Y: 5}, 100, nil), "filled with none")
}

func TestPointGridIsFilledAgainWithoutAllocating(t *testing.T) {
	random := rand.New(rand.NewSource(5))
	points := make([]math.Vector, 60)
	move := func() {
		for i := range points {
			points[i] = math.Vector{X: random.Float32() * 2000, Y: random.Float32() * 1000}
		}
	}

	g := NewPointGrid(128)
	move()
	g.Fill(points)

	near := make([]int32, 0, len(points))
	allocs := testing.AllocsPerRun(50, func() {
		move()
		g.Fill(points)
		near = g.Near(points[0], 300, near[:0])
	})
	assert.Zero(t, allocs)
}

func TestNewPointGridNeedsACellSize(t *testing.T) {
	assert.Panics(t, func() { NewPointGrid(0) })
}
