package world

import "github.com/efritz/lunar-fever/internal/common/math"

// A blocked spot is a place where an npc found a body blocking its way. An npc that reroutes
// keeps its path clear of the spots it has found for as long as there is a path that is.
type blockedSpot struct {
	position    math.Vector
	reach       float32 // how close to the spot a path may come
	remainingMs int64   // how much longer the spot is avoided once nothing is standing there
}

const (
	// blockedSpotReach is how close to a blocked spot a path may come at first. A body
	// standing at the spot would be in the way of an npc passing any closer.
	blockedSpotReach = avoidanceRadius + 8

	// A path that passes just outside the reach of a spot may still be one that an npc
	// cannot follow, since it also has to keep off the walls. Each time an npc is blocked at
	// the same spot again, the spot's reach grows by blockedSpotReachStep up to
	// maxBlockedSpotReach.
	blockedSpotReachStep = float32(32)
	maxBlockedSpotReach  = float32(192)
)

const (
	// blockedSpotRadius is how far a body may be from a blocked spot and still be the one
	// standing at it.
	blockedSpotRadius = float32(32)

	// blockedSpotGraceMs is how long an npc goes on avoiding a blocked spot once there is no
	// longer a body at it. Without this an npc on its way around would turn back the moment
	// the body shifted, and then find it still in the way.
	blockedSpotGraceMs = int64(2000)
)

// blockSpot makes an npc avoid the place where a body is standing. An npc that is already
// avoiding that place has found its way around blocked as well, and gives it a wider berth.
func blockSpot(component *PathfindingComponent, body math.Vector) {
	for i, spot := range component.blockedSpots {
		if spot.position.Sub(body).Len() <= blockedSpotRadius {
			component.blockedSpots[i] = blockedSpot{
				position:    body,
				reach:       math.Min(spot.reach+blockedSpotReachStep, maxBlockedSpotReach),
				remainingMs: blockedSpotGraceMs,
			}
			return
		}
	}

	component.blockedSpots = append(component.blockedSpots, blockedSpot{
		position:    body,
		reach:       blockedSpotReach,
		remainingMs: blockedSpotGraceMs,
	})
}

// releaseSpots stops an npc avoiding the spots that have had no body at them for a while.
func releaseSpots(component *PathfindingComponent, neighbors []avoidanceNeighbor, elapsedMs int64) {
	spots := component.blockedSpots[:0]
	for _, spot := range component.blockedSpots {
		for _, neighbor := range neighbors {
			if neighbor.Position.Sub(spot.position).Len() <= blockedSpotRadius {
				spot.remainingMs = blockedSpotGraceMs + elapsedMs
			}
		}

		if spot.remainingMs -= elapsedMs; spot.remainingMs > 0 {
			spots = append(spots, spot)
		}
	}

	component.blockedSpots = spots
}

// legBlocked returns true if walking in a straight line from one point to another would
// bring an npc within reach of a blocked spot. A leg that starts within reach of a spot and
// only gets further from it is not blocked, as otherwise an npc standing near one could not
// leave.
func legBlocked(from, to math.Vector, blocked []blockedSpot) bool {
	if from.Equal(to) {
		return false
	}

	for _, spot := range blocked {
		closest := closestPointOnSegment(spot.position, from, to)
		if !closest.Equal(from) && spot.position.Sub(closest).Len() <= spot.reach {
			return true
		}
	}

	return false
}
