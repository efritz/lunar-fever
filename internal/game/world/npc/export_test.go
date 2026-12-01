package npc

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// RouteRefreshMs is how long an npc follows the nodes it holds, for the tests outside the
// package.
const RouteRefreshMs = routeRefreshMs

// HeldWay is the way an npc was given on the last update, beside the way a search from
// where it stood would have given it.
type HeldWay struct {
	// Followed is true if the way was worked out through nodes that were searched for on
	// an earlier update, and AgeMs is how long ago that was.
	Followed bool
	AgeMs    int64

	// Length and FreshLength are how long the two ways are, and SameNodes is true if they
	// pass through the same nodes of the navigation graph.
	Length      float32
	FreshLength float32
	SameNodes   bool
}

// CompareHeldWay searches afresh for the way of an npc from where its held way starts, with
// everything the held way was searched for with. The flag is false if the npc was not given
// the way it holds on the last update, or holds none.
func CompareHeldWay(w *world.World, path *PathfindingComponent) (HeldWay, bool) {
	planned := &path.planned
	if path.Target == nil || !planned.held || !planned.found || len(planned.waypoints) == 0 || len(path.Waypoints) == 0 {
		return HeldWay{}, false
	}
	if &path.Waypoints[0] != &planned.waypoints[0] {
		return HeldWay{}, false
	}

	blocked := planned.obstructions
	if planned.fallback {
		blocked = nil
	}

	enter := newMovementSystem(w).entering(path, planned.position)
	waypoints, route, ok := w.Mesh().PlanWhere(planned.position, planned.goal, blocked, enter)
	if !ok {
		return HeldWay{}, false
	}

	return HeldWay{
		Followed:    planned.ageMs > 0,
		AgeMs:       planned.ageMs,
		Length:      wayLength(planned.position, planned.waypoints),
		FreshLength: wayLength(planned.position, waypoints),
		SameNodes:   slices.Equal(route, planned.route),
	}, true
}

// wayLength returns how far it is from a position along the given waypoints.
func wayLength(from math.Vector, waypoints []math.Vector) float32 {
	total := float32(0)
	for _, waypoint := range waypoints {
		total += waypoint.Sub(from).Len()
		from = waypoint
	}

	return total
}
