package navmesh

import (
	"math/rand"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What the grid is held to: the answers of looking at every triangle in order.

func nearestOfAll(triangles []Bound, point math.Vector, closest bool) (nearest int, distance float32) {
	nearest = -1
	for i, triangle := range triangles {
		d := triangle.DistanceTo(point)
		if closest {
			d = triangle.ClosestPoint(point).Sub(point).Len()
		}

		if nearest < 0 || d < distance {
			nearest, distance = i, d
		}
	}

	return nearest, distance
}

func withinOfAll(triangles []Bound, point math.Vector, distance float32) []Bound {
	var within []Bound
	for _, triangle := range triangles {
		if triangle.DistanceTo(point) <= distance {
			within = append(within, triangle)
		}
	}

	return within
}

// gridTestPoints returns points to ask a mesh about: every corner of every triangle and
// the middle of every side, where two or more triangles are as near as each other, and
// points scattered over the mesh, around it, and far from it.
func gridTestPoints(triangles []Bound) []math.Vector {
	var points []math.Vector
	bounds := math.BoundsOf()

	for _, triangle := range triangles {
		for i, vertex := range triangle.Vertices {
			next := triangle.Vertices[(i+1)%len(triangle.Vertices)]
			points = append(points, vertex, vertex.Add(next).Divs(2))
			bounds = bounds.Including(vertex)
		}
	}

	random := rand.New(rand.NewSource(1))
	scatter := func(n int, margin float32) {
		for range n {
			points = append(points, math.Vector{
				X: bounds.Min.X - margin + random.Float32()*(bounds.Width()+2*margin),
				Y: bounds.Min.Y - margin + random.Float32()*(bounds.Height()+2*margin),
			})
		}
	}
	scatter(2000, 0)
	scatter(1000, 200)
	scatter(200, 5000)

	// On the lines between cells, and at their corners
	for x := bounds.Min.X - 128; x <= bounds.Max.X+128; x += 64 {
		for y := bounds.Min.Y - 128; y <= bounds.Max.Y+128; y += 64 {
			points = append(points, math.Vector{X: x, Y: y}, math.Vector{X: x + 32, Y: y})
		}
	}

	return points
}

func gridTestMeshes(t *testing.T) map[string]*Mesh {
	t.Helper()

	hollow := maps.NewTileMap(30, 20)
	for row := 2; row <= 17; row++ {
		for col := 2; col <= 27; col++ {
			if row < 5 || row > 14 || col < 5 || col > 24 {
				hollow.AddFloor(row, col)
			}
		}
	}

	return map[string]*Mesh{
		"the test map":           NewMesh(Construct(maps.NewTestMap())),
		"a ring around a hollow": NewMesh(Construct(hollow)),
	}
}

func TestTriangleGridFindsTheNearestTriangleThatLookingAtAllFinds(t *testing.T) {
	for name, mesh := range gridTestMeshes(t) {
		t.Run(name, func(t *testing.T) {
			require.NotEmpty(t, mesh.triangles)

			for _, point := range gridTestPoints(mesh.triangles) {
				for _, closest := range []bool{false, true} {
					expected, expectedDistance := nearestOfAll(mesh.triangles, point, closest)
					nearest, distance := mesh.grid.nearest(point, closest)

					require.Equal(t, expected, nearest, "nearest to %v", point)
					require.Equal(t, expectedDistance, distance, "nearest to %v", point)
				}
			}
		})
	}
}

func TestTriangleGridFindsTheTrianglesWithinADistanceThatLookingAtAllFinds(t *testing.T) {
	for name, mesh := range gridTestMeshes(t) {
		t.Run(name, func(t *testing.T) {
			var within []Bound
			for i, point := range gridTestPoints(mesh.triangles) {
				for _, distance := range []float32{0, 0.5, 30, 64, 100, 700} {
					// Not every distance at every point, which would be slow for nothing
					if distance > 100 && i%20 != 0 {
						continue
					}

					within = mesh.grid.within(point, distance, within[:0])
					expected := withinOfAll(mesh.triangles, point, distance)
					require.Equal(t, len(expected), len(within), "within %v of %v", distance, point)
					for j := range expected {
						require.Equal(t, expected[j].ID, within[j].ID, "within %v of %v", distance, point)
					}
				}
			}
		})
	}
}

func TestTriangleGridFindsAnyTriangleWithinADistanceThatLookingAtAllFinds(t *testing.T) {
	for name, mesh := range gridTestMeshes(t) {
		t.Run(name, func(t *testing.T) {
			for _, point := range gridTestPoints(mesh.triangles) {
				for _, distance := range []float32{0, 0.5, 30, 100} {
					expected := len(withinOfAll(mesh.triangles, point, distance)) > 0
					require.Equal(t, expected, mesh.grid.any(point, distance), "within %v of %v", distance, point)
				}
			}
		})
	}
}

func TestTriangleGridOfNoTriangles(t *testing.T) {
	grid := newTriangleGrid(nil)

	nearest, _ := grid.nearest(math.Vector{X: 5, Y: 5}, false)
	assert.Equal(t, -1, nearest)
	assert.Empty(t, grid.within(math.Vector{X: 5, Y: 5}, 100, nil))

	mesh := NewMesh(Construct(maps.NewTileMap(4, 4)))
	_, ok := mesh.ClosestPoint(math.Vector{X: 5, Y: 5})
	assert.False(t, ok)
	_, _, ok = mesh.Plan(math.Vector{X: 5, Y: 5}, math.Vector{X: 50, Y: 50}, nil)
	assert.False(t, ok)
}

// The numbers of the questions come round without one being taken for another.
func TestTriangleGridQuestionNumbersComeRound(t *testing.T) {
	mesh := NewMesh(Construct(maps.NewTestMap()))
	point := maps.TileCenter(3, 3)
	expected, _ := nearestOfAll(mesh.triangles, point, false)

	mesh.grid.nearest(point, false)
	mesh.grid.question = ^uint32(0)

	nearest, _ := mesh.grid.nearest(point, false)
	assert.Equal(t, expected, nearest)
	assert.Equal(t, uint32(1), mesh.grid.question)
}
