package datastructures

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

// pointGridMaxSide is the most cells a point grid has along a side. Points spread further
// than that many cells are filed in the cells along the edge, so one point far from the
// rest costs a longer look along that edge and not a grid the size of the gap.
const pointGridMaxSide = 64

// PointGrid finds the points near a place without looking at every point. It is for points
// that all move at once, such as the bodies of a crowd on each update: it is filled with
// all of them and asked many times, and filled again when they have moved. A point is known
// by where it was among the points the grid was filled with.
//
// Where SpatialGrid keeps rectangles by key and moves one at a time, this keeps nothing
// from one fill to the next, and filling it is one pass over the points that allocates
// only when there are more of them, or more cells, than there have been.
//
// A grid is not safe for use from more than one goroutine.
type PointGrid struct {
	cellSize float32
	origin   math.Vector
	cols     int
	rows     int

	// starts holds, for each cell in row-major order, where its points begin in items, with
	// one more at the end for where the last cell's stop. The points of a cell are in the
	// order they were given.
	starts []int32
	items  []int32

	// cellOf is scratch space for the cell of each point while the grid is filled.
	cellOf []int32
}

// NewPointGrid creates a grid, with no points in it, whose cells are cellSize wide and high.
func NewPointGrid(cellSize float32) *PointGrid {
	if !(cellSize > 0) {
		panic("datastructures: the cells of a point grid must have a size")
	}

	return &PointGrid{cellSize: cellSize, cols: 1, rows: 1, starts: make([]int32, 2)}
}

// Fill puts the given points in the grid in place of the ones it held. The grid covers the
// points it is given, wherever they are.
func (g *PointGrid) Fill(points []math.Vector) {
	bounds := math.BoundsOf(points...)

	g.origin = bounds.Min
	g.cols = min(cellsAlong(bounds.Width(), g.cellSize), pointGridMaxSide)
	g.rows = min(cellsAlong(bounds.Height(), g.cellSize), pointGridMaxSide)

	cells := g.cols * g.rows
	if cap(g.starts) < cells+1 {
		g.starts = make([]int32, cells+1)
	}
	g.starts = g.starts[:cells+1]
	clear(g.starts)

	if cap(g.cellOf) < len(points) {
		g.cellOf = make([]int32, len(points))
		g.items = make([]int32, len(points))
	}
	g.cellOf, g.items = g.cellOf[:len(points)], g.items[:len(points)]

	// Count the points of each cell, one cell along, so that summing the counts leaves in
	// each cell where its points begin.
	for i, point := range points {
		cell := int32(g.rowOf(point.Y)*g.cols + g.colOf(point.X))
		g.cellOf[i] = cell
		g.starts[cell+1]++
	}
	for cell := range cells {
		g.starts[cell+1] += g.starts[cell]
	}

	// Each point is put where its cell's next one goes, which moves the start of the cell
	// to where the next cell's was. The starts are then one cell along from where they
	// belong, and are moved back.
	for i, cell := range g.cellOf {
		g.items[g.starts[cell]] = int32(i)
		g.starts[cell]++
	}
	copy(g.starts[1:], g.starts[:cells])
	g.starts[0] = 0
}

// Near appends to the given slice every point within a distance of a place, by where each
// was among the points the grid was filled with, and returns the slice. It appends others
// as well, which are in the same cells as those: whoever asks measures the ones it is
// given. The points come in the order of their cells, which is the same on every run but
// is not the order they were filled in.
func (g *PointGrid) Near(center math.Vector, distance float32, near []int32) []int32 {
	minCol, maxCol := g.colOf(center.X-distance), g.colOf(center.X+distance)
	minRow, maxRow := g.rowOf(center.Y-distance), g.rowOf(center.Y+distance)

	for row := minRow; row <= maxRow; row++ {
		// The cells of a row lie one after another, and so do their points.
		from, to := g.starts[row*g.cols+minCol], g.starts[row*g.cols+maxCol+1]
		near = append(near, g.items[from:to]...)
	}

	return near
}

func (g *PointGrid) colOf(x float32) int { return g.cellAlong(x-g.origin.X, g.cols) }
func (g *PointGrid) rowOf(y float32) int { return g.cellAlong(y-g.origin.Y, g.rows) }

// cellAlong returns the column or row, of n, that a distance from the origin falls in. A
// distance before the first or past the last is in the first or the last, and so is one
// that is no number. It never decreases as the distance grows, which is what puts a point
// between two others in a cell between theirs.
func (g *PointGrid) cellAlong(distance float32, n int) int {
	cell := distance / g.cellSize

	// Compared as floats, since a float that is out of the range of an int converts to no
	// particular one.
	if !(cell > 0) {
		return 0
	}
	if cell >= float32(n-1) {
		return n - 1
	}

	return int(cell)
}
