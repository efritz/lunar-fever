package navmesh

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

// triangleGridCell is the width and height of a cell of the grid the triangles of a mesh
// are filed in: a tile, which is about the size of the rooms' smaller triangles.
const triangleGridCell = float32(constants.TileSize)

// triangleGridSlack is taken off the distance that the triangles not yet looked at are
// known to be beyond, so that a distance that rounds differently from one way of working
// it out to another never ends a search early.
const triangleGridSlack = float32(1)

// triangleGrid finds the triangles of a mesh that are near a point without measuring the
// distance to every one. Each triangle is filed under every cell that its bounds touch.
//
// It gives the answers that looking at every triangle in order gives, to the last bit: of
// two triangles as near as each other it is the one that comes first. It keeps what a
// question writes down as it goes, so asking allocates nothing, and is not for two
// questions at once.
type triangleGrid struct {
	triangles []Bound

	// origin is the top left corner of the first cell, and cols and rows how many cells
	// there are each way.
	origin     math.Vector
	cols, rows int

	// cells holds, for each cell, the triangles filed under it, by their place among
	// the triangles and in that order.
	cells [][]int32

	// question numbers the questions asked. A triangle that has been looked at for the
	// one being asked has its number in seen, so that one filed under several cells is
	// looked at once.
	question uint32
	seen     []uint32

	// found holds the triangles gathered for the question being asked.
	found []int32
}

func newTriangleGrid(triangles []Bound) *triangleGrid {
	g := &triangleGrid{triangles: triangles, seen: make([]uint32, len(triangles))}
	if len(triangles) == 0 {
		return g
	}

	bounds := math.BoundsOf()
	for _, triangle := range triangles {
		for _, vertex := range triangle.Vertices {
			bounds = bounds.Including(vertex)
		}
	}

	g.origin = bounds.Min
	g.cols, g.rows = g.cell(bounds.Max)
	g.cols, g.rows = g.cols+1, g.rows+1
	g.cells = make([][]int32, g.cols*g.rows)

	for i, triangle := range triangles {
		area := math.BoundsOf(triangle.Vertices...)
		fromCol, fromRow := g.cell(area.Min)
		toCol, toRow := g.cell(area.Max)

		for row := fromRow; row <= toRow; row++ {
			for col := fromCol; col <= toCol; col++ {
				g.cells[row*g.cols+col] = append(g.cells[row*g.cols+col], int32(i))
			}
		}
	}

	return g
}

// cell returns the column and row of the cell that a point is in, which are not on the
// grid for a point that is off it.
func (g *triangleGrid) cell(point math.Vector) (col, row int) {
	return int(stdmath.Floor(float64((point.X - g.origin.X) / triangleGridCell))), int(stdmath.Floor(float64((point.Y - g.origin.Y) / triangleGridCell)))
}

// ask begins a question.
func (g *triangleGrid) ask() {
	g.question++
	if g.question == 0 {
		// The numbers have come round, and one written long ago could be taken for this
		clear(g.seen)
		g.question = 1
	}

	g.found = g.found[:0]
}

// gather adds the triangles filed under a cell that have not been looked at for this
// question to those found.
func (g *triangleGrid) gather(col, row int) {
	for _, i := range g.cells[row*g.cols+col] {
		if g.seen[i] != g.question {
			g.seen[i] = g.question
			g.found = append(g.found, i)
		}
	}
}

// nearest returns the place among the triangles of the one nearest a point, and how far
// that is, or -1 if there are none. Of two as near as each other it is the first. The
// distance is that of the triangle itself (Bound.DistanceTo), or with closest that from the
// point to the closest point of it (Bound.ClosestPoint), which is the same distance worked
// out another way.
//
// It looks at the triangles of the cell the point is in, then of the ring of cells around
// that, and so on outward. A triangle not yet looked at after a ring lies wholly beyond
// it, and so at least as far from the point as the ring is wide, which ends the search
// once something nearer than that has been found.
func (g *triangleGrid) nearest(point math.Vector, closest bool) (nearest int, distance float32) {
	nearest = -1
	if len(g.triangles) == 0 {
		return nearest, 0
	}

	g.ask()
	col, row := g.cell(point)

	for ring := 0; ; ring++ {
		g.found = g.found[:0]

		for r := max(row-ring, 0); r <= min(row+ring, g.rows-1); r++ {
			if r == row-ring || r == row+ring {
				for c := max(col-ring, 0); c <= min(col+ring, g.cols-1); c++ {
					g.gather(c, r)
				}

				continue
			}

			if c := col - ring; c >= 0 && c < g.cols {
				g.gather(c, r)
			}
			if c := col + ring; c >= 0 && c < g.cols {
				g.gather(c, r)
			}
		}

		for _, i := range g.found {
			var d float32
			if closest {
				d = g.triangles[i].ClosestPoint(point).Sub(point).Len()
			} else {
				d = g.triangles[i].DistanceTo(point)
			}

			if nearest < 0 || d < distance || (d == distance && int(i) < nearest) {
				nearest, distance = int(i), d
			}
		}

		// The ring around the cell of the point is one that every triangle in it has
		// been looked at before anything is taken to be the nearest
		if nearest >= 0 && ring >= 1 && distance < float32(ring)*triangleGridCell-triangleGridSlack {
			return nearest, distance
		}

		if col-ring <= 0 && col+ring >= g.cols-1 && row-ring <= 0 && row+ring >= g.rows-1 {
			return nearest, distance
		}
	}
}

// any returns true if a triangle lies within a distance of a point: what looking at every
// triangle for one that near says, without looking at those filed far from the point.
func (g *triangleGrid) any(point math.Vector, distance float32) bool {
	if len(g.triangles) == 0 || distance < 0 {
		return false
	}

	reach := math.Vector{X: distance, Y: distance}
	fromCol, fromRow := g.cell(point.Sub(reach))
	toCol, toRow := g.cell(point.Add(reach))

	for row := max(fromRow, 0); row <= min(toRow, g.rows-1); row++ {
		for col := max(fromCol, 0); col <= min(toCol, g.cols-1); col++ {
			for _, i := range g.cells[row*g.cols+col] {
				if g.triangles[i].DistanceTo(point) <= distance {
					return true
				}
			}
		}
	}

	return false
}

// within appends the triangles within a distance of a point to the given slice, in their
// order among the triangles.
func (g *triangleGrid) within(point math.Vector, distance float32, triangles []Bound) []Bound {
	if len(g.triangles) == 0 || distance < 0 {
		return triangles
	}

	g.ask()

	reach := math.Vector{X: distance, Y: distance}
	fromCol, fromRow := g.cell(point.Sub(reach))
	toCol, toRow := g.cell(point.Add(reach))

	for row := max(fromRow, 0); row <= min(toRow, g.rows-1); row++ {
		for col := max(fromCol, 0); col <= min(toCol, g.cols-1); col++ {
			g.gather(col, row)
		}
	}

	slices.Sort(g.found)

	for _, i := range g.found {
		if g.triangles[i].DistanceTo(point) <= distance {
			triangles = append(triangles, g.triangles[i])
		}
	}

	return triangles
}
