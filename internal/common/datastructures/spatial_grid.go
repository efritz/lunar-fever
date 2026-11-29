package datastructures

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

// SpatialGrid finds the things near a place without looking at every thing. Each thing is a
// key with the rectangle that bounds it, and a query visits the keys whose rectangles touch
// an area.
//
// The grid divides a fixed area into square cells and lists in each cell the rectangles that
// touch it. That suits things of about the size of a cell that are spread over a bounded
// area: a rectangle is listed in a few cells, and one that stays within the same cells is
// moved by writing its new bounds. A rectangle that reaches past the area is listed in the
// cells along the edge it passes, so it is still found, only less quickly.
//
// A grid is not safe for use from more than one goroutine.
type SpatialGrid[K comparable] struct {
	origin   math.Vector
	cellSize float32
	cols     int
	rows     int

	// cells lists, for each cell in row-major order, the slots of the rectangles that touch
	// it.
	cells [][]int32

	// slots holds what was put in the grid. The slot of a key that was removed is reused,
	// which freeSlots lists.
	slots     []spatialSlot[K]
	freeSlots []int32
	slotByKey map[K]int32

	// queries counts the queries that are running, during which the grid may not change.
	queries int
}

type spatialSlot[K comparable] struct {
	key    K
	bounds math.Rect
	span   cellSpan
}

// cellSpan is a block of cells, from its first column and row through its last. A span whose
// last column or row comes before its first holds no cells.
type cellSpan struct {
	minCol, minRow int
	maxCol, maxRow int
}

// NewSpatialGrid creates a grid over an area whose cells are cellSize wide and high.
func NewSpatialGrid[K comparable](area math.Rect, cellSize float32) *SpatialGrid[K] {
	if !(cellSize > 0) {
		panic("datastructures: the cells of a spatial grid must have a size")
	}

	cols := cellsAlong(area.Width(), cellSize)
	rows := cellsAlong(area.Height(), cellSize)

	return &SpatialGrid[K]{
		origin:    area.Min,
		cellSize:  cellSize,
		cols:      cols,
		rows:      rows,
		cells:     make([][]int32, cols*rows),
		slotByKey: map[K]int32{},
	}
}

// cellsAlong returns how many cells it takes to cover a length, which is at least one.
func cellsAlong(length, cellSize float32) int {
	if !(length > 0) {
		return 1
	}

	n := int(length / cellSize)
	if float32(n)*cellSize < length {
		n++
	}

	return max(n, 1)
}

// Len returns the number of keys in the grid.
func (g *SpatialGrid[K]) Len() int {
	return len(g.slotByKey)
}

// Bounds returns the rectangle that a key was last set to.
func (g *SpatialGrid[K]) Bounds(key K) (math.Rect, bool) {
	slot, ok := g.slotByKey[key]
	if !ok {
		return math.Rect{}, false
	}

	return g.slots[slot].bounds, true
}

// Set puts a key in the grid with the rectangle that bounds it, or moves a key that is in
// the grid to new bounds.
func (g *SpatialGrid[K]) Set(key K, bounds math.Rect) {
	g.assertNoQuery()

	span := g.spanOf(bounds)

	if slot, ok := g.slotByKey[key]; ok {
		// Most moves are small, and leave the rectangle touching the cells it did.
		if g.slots[slot].span != span {
			g.unlist(slot)
			g.slots[slot].span = span
			g.list(slot)
		}
		g.slots[slot].bounds = bounds

		return
	}

	var slot int32
	if n := len(g.freeSlots); n > 0 {
		slot = g.freeSlots[n-1]
		g.freeSlots = g.freeSlots[:n-1]
	} else {
		slot = int32(len(g.slots))
		g.slots = append(g.slots, spatialSlot[K]{})
	}

	g.slots[slot] = spatialSlot[K]{key: key, bounds: bounds, span: span}
	g.slotByKey[key] = slot
	g.list(slot)
}

// Remove takes a key out of the grid. Removing a key that is not in the grid does nothing.
func (g *SpatialGrid[K]) Remove(key K) {
	g.assertNoQuery()

	slot, ok := g.slotByKey[key]
	if !ok {
		return
	}

	g.unlist(slot)
	delete(g.slotByKey, key)
	g.slots[slot] = spatialSlot[K]{}
	g.freeSlots = append(g.freeSlots, slot)
}

// Query visits each key whose rectangle overlaps or touches an area, once, with its
// rectangle. It stops when visit returns false. Keys are visited in an order that the same
// calls on a grid always give, which is not the order of the keys: a caller that needs one
// sorts what it is given. The grid may not be changed while it is queried.
func (g *SpatialGrid[K]) Query(area math.Rect, visit func(key K, bounds math.Rect) bool) {
	g.queries++
	defer func() { g.queries-- }()

	span := g.spanOf(area)

	for row := span.minRow; row <= span.maxRow; row++ {
		for col := span.minCol; col <= span.maxCol; col++ {
			for _, slot := range g.cells[row*g.cols+col] {
				s := &g.slots[slot]

				// A rectangle is listed in every cell it touches. Of the cells it shares
				// with the area, it is visited from the first.
				if col != max(span.minCol, s.span.minCol) || row != max(span.minRow, s.span.minRow) {
					continue
				}

				if s.bounds.Intersects(area) && !visit(s.key, s.bounds) {
					return
				}
			}
		}
	}
}

// QueryRadius visits each key whose rectangle comes within a distance of a point, as Query
// does.
func (g *SpatialGrid[K]) QueryRadius(center math.Vector, radius float32, visit func(key K, bounds math.Rect) bool) {
	reach := math.Vector{X: radius, Y: radius}
	area := math.Rect{Min: center.Sub(reach), Max: center.Add(reach)}

	g.Query(area, func(key K, bounds math.Rect) bool {
		return bounds.DistanceTo(center) > radius || visit(key, bounds)
	})
}

func (g *SpatialGrid[K]) assertNoQuery() {
	if g.queries != 0 {
		panic("datastructures: a spatial grid was changed while it was being queried")
	}
}

// spanOf returns the cells that a rectangle touches. A rectangle that holds nothing, such as
// the bounds of no points, touches none.
func (g *SpatialGrid[K]) spanOf(bounds math.Rect) cellSpan {
	if !(bounds.Min.X <= bounds.Max.X && bounds.Min.Y <= bounds.Max.Y) {
		return cellSpan{maxCol: -1, maxRow: -1}
	}

	return cellSpan{
		minCol: g.cellAlong(bounds.Min.X-g.origin.X, g.cols),
		minRow: g.cellAlong(bounds.Min.Y-g.origin.Y, g.rows),
		maxCol: g.cellAlong(bounds.Max.X-g.origin.X, g.cols),
		maxRow: g.cellAlong(bounds.Max.Y-g.origin.Y, g.rows),
	}
}

// cellAlong returns the column or row, of n, that a distance from the origin falls in. A
// distance before the first or past the last is in the first or the last.
func (g *SpatialGrid[K]) cellAlong(distance float32, n int) int {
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

func (g *SpatialGrid[K]) list(slot int32) {
	span := g.slots[slot].span

	for row := span.minRow; row <= span.maxRow; row++ {
		for col := span.minCol; col <= span.maxCol; col++ {
			cell := &g.cells[row*g.cols+col]
			*cell = append(*cell, slot)
		}
	}
}

func (g *SpatialGrid[K]) unlist(slot int32) {
	span := g.slots[slot].span

	for row := span.minRow; row <= span.maxRow; row++ {
		for col := span.minCol; col <= span.maxCol; col++ {
			cell := &g.cells[row*g.cols+col]

			for i, listed := range *cell {
				if listed == slot {
					last := len(*cell) - 1
					(*cell)[i] = (*cell)[last]
					*cell = (*cell)[:last]

					break
				}
			}
		}
	}
}
