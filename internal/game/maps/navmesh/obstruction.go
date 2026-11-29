package navmesh

import "github.com/efritz/lunar-fever/internal/common/math"

// An Obstruction is a place that a path has to keep clear of, such as where a body is
// standing in the way.
type Obstruction struct {
	Position math.Vector
	Reach    float32 // how close to the position a path may come
}

// legBlocked returns true if walking in a straight line from one point to another would
// bring a walker within reach of a obstruction. A leg that starts within reach of one and
// only gets further from it is not blocked, as otherwise something standing near one could not
// leave.
func legBlocked(from, to math.Vector, blocked []Obstruction) bool {
	if from.Equal(to) {
		return false
	}

	for _, spot := range blocked {
		closest := math.ClosestPointOnSegment(spot.Position, from, to)
		if !closest.Equal(from) && spot.Position.Sub(closest).Len() <= spot.Reach {
			return true
		}
	}

	return false
}
