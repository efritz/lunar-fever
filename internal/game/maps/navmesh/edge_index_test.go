package navmesh

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

// The index answers as asking every edge in turn does, for segments along a line with edges and
// along one without, and for a segment along no axis.
func TestEdgeIndexAnswersAsEveryEdgeDoes(t *testing.T) {
	edges := []Edge{
		newEdge(math.Vector{X: 64, Y: 0}, math.Vector{X: 64, Y: 128}),
		newEdge(math.Vector{X: 0, Y: 64}, math.Vector{X: 64, Y: 64}),
		newEdge(math.Vector{X: 64, Y: 64}, math.Vector{X: 192, Y: 64}),
		newEdge(math.Vector{X: 0, Y: 0}, math.Vector{X: 10, Y: 10}),
	}
	index := newEdgeIndex(edges)

	var points []math.Vector
	for x := float32(-64); x <= 256; x += 32 {
		for y := float32(-64); y <= 256; y += 32 {
			points = append(points, math.Vector{X: x, Y: y})
		}
	}

	for _, a := range points {
		for _, b := range points {
			want := false
			for _, edge := range edges {
				want = want || axisAlignedSegmentsOverlap(a, b, edge.From, edge.To)
			}

			assert.Equal(t, want, index.overlaps(a, b), "%v to %v", a, b)
		}
	}
}
