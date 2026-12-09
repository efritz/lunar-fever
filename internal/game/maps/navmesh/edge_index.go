package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

// edgeIndex finds the walls that lie along a segment without looking at every wall of the
// map. A wall can overlap a segment only if it is on the same line (axisAlignedSegmentsOverlap),
// so the edges are held by the line they lie on: the x of a vertical one and the y of a
// horizontal one.
type edgeIndex struct {
	vertical   map[float32][]Edge
	horizontal map[float32][]Edge
}

// newEdgeIndex indexes edges. An edge that is not along an axis lies on no line and overlaps
// nothing, as axisAlignedSegmentsOverlap says.
func newEdgeIndex(edges []Edge) *edgeIndex {
	index := &edgeIndex{vertical: map[float32][]Edge{}, horizontal: map[float32][]Edge{}}
	for _, edge := range edges {
		switch {
		case edge.From.X == edge.To.X:
			index.vertical[edge.From.X] = append(index.vertical[edge.From.X], edge)
		case edge.From.Y == edge.To.Y:
			index.horizontal[edge.From.Y] = append(index.horizontal[edge.From.Y], edge)
		}
	}

	return index
}

// overlaps returns true if any edge of the index overlaps the segment from a to b, exactly as
// axisAlignedSegmentsOverlap does for each edge in turn.
func (e *edgeIndex) overlaps(a, b math.Vector) bool {
	if a.X == b.X {
		for _, edge := range e.vertical[a.X] {
			if axisAlignedSegmentsOverlap(a, b, edge.From, edge.To) {
				return true
			}
		}
	}

	if a.Y == b.Y {
		for _, edge := range e.horizontal[a.Y] {
			if axisAlignedSegmentsOverlap(a, b, edge.From, edge.To) {
				return true
			}
		}
	}

	return false
}
