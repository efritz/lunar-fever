package maps

import "github.com/efritz/lunar-fever/internal/common/math"

type Bound struct {
	ID       int
	Vertices []math.Vector
}

var boundID = 0

func newBound(vertices ...math.Vector) Bound {
	boundID++

	return Bound{
		ID:       boundID,
		Vertices: vertices,
	}
}

//
//

type Edge struct {
	From math.Vector
	To   math.Vector
}

func newEdge(from, to math.Vector) Edge {
	return Edge{
		From: from,
		To:   to,
	}
}
