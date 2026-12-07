package npc

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// avoidanceNeighbor is a body that an npc should not walk into.
type avoidanceNeighbor struct {
	Entity   entity.Entity
	Position math.Vector
	Velocity math.Vector
}

const (
	// avoidanceRadius is how close the centers of two bodies may come. Two scientists touch
	// when their centers are between 48 and 52 units apart, depending on how they are turned.
	avoidanceRadius = 2*constants.AgentRadius + 4

	// avoidanceContactRadius is how close the centers of two bodies are when they touch
	// whichever way they are turned.
	avoidanceContactRadius = 2*constants.AgentRadius - 4

	// avoidanceHorizonMs is how far ahead a collision matters. A velocity that would not
	// bring the npc within avoidanceRadius of a body in this time is as good as a free one.
	avoidanceHorizonMs = float32(1200)

	// avoidanceMinTimeMs is the least time to a collision that an npc accepts. A body takes a
	// moment to change its velocity, so an npc that kept moving until the last instant would
	// touch the body it was stopping for.
	avoidanceMinTimeMs = float32(300)

	// avoidanceMinRelativeSpeed is the least speed at which two bodies can approach one
	// another and be expected to meet.
	avoidanceMinRelativeSpeed = float32(0.0001)

	// avoidanceLookahead is how far along a new direction the navigation mesh must extend
	// for the npc to turn that way.
	avoidanceLookahead = float32(24)

	// These weigh the reasons to prefer one velocity to another: staying close to the
	// velocity the npc wants, not changing the velocity it has, and not colliding soon. A
	// collision avoidanceHorizonMs/2 away costs as much as stopping.
	avoidancePreferredWeight = float32(1.0)
	avoidanceCurrentWeight   = float32(0.2)
	avoidanceCollisionWeight = float32(1.0)
	avoidanceMaxCollision    = float32(50)

	// avoidanceLeftCost makes passing on the right slightly cheaper than passing on the left,
	// so that two npcs meeting head on step to opposite sides.
	avoidanceLeftCost = float32(0.05)
)

var (
	// The directions an npc considers, in radians either side of the one it wants to go in,
	// and the fractions of the speed it wants to go at.
	avoidanceAngles = []float32{
		15 * stdmath.Pi / 180, 30 * stdmath.Pi / 180, 45 * stdmath.Pi / 180, 60 * stdmath.Pi / 180,
		75 * stdmath.Pi / 180, 90 * stdmath.Pi / 180, 120 * stdmath.Pi / 180, 150 * stdmath.Pi / 180,
	}
	avoidanceSpeedFactors = []float32{1, 0.6, 0.3}
)

// avoid returns the velocity closest to the preferred one that does not soon bring an npc
// into another body. It considers a fixed set of velocities and returns the cheapest.
//
// An npc that may sidestep considers directions to either side of the preferred one, as long
// as the navigation mesh extends that way. One that may not considers only slowing down.
//
// The approaches are those of the bodies around the npc (approachesTo).
//
// The preferred velocity is the one the npc is steered toward, and referenceSpeed its usual
// magnitude. A body settles at cruiseFactor of the velocity it is steered toward, so that is
// the fraction of each velocity used to predict where the npc will be.
func avoid(
	position, velocity, preferred math.Vector,
	approaches []approach,
	walkable func(point math.Vector) bool,
	sidestep bool,
	referenceSpeed, cruiseFactor float32,
) math.Vector {
	if t, _ := firstApproach(approaches, preferred.Muls(cruiseFactor)); t >= avoidanceHorizonMs {
		return preferred
	}

	// wanted is what a velocity costs for not being the one preferred or the one the npc has.
	// It is the least that the velocity can cost: a collision only adds to it.
	wanted := func(candidate math.Vector) float32 {
		cost := avoidancePreferredWeight * candidate.Sub(preferred).Len() / referenceSpeed
		cost += avoidanceCurrentWeight * candidate.Muls(cruiseFactor).Sub(velocity).Len() / referenceSpeed
		return cost
	}

	// cost is wanted with what a collision costs added to it.
	cost := func(candidate math.Vector, cost float32) float32 {
		if t, _ := firstApproach(approaches, candidate.Muls(cruiseFactor)); t < avoidanceHorizonMs {
			penalty := float32(avoidanceMaxCollision)
			if t >= avoidanceMinTimeMs {
				penalty = min(penalty, avoidanceHorizonMs/t-1)
			}
			cost += avoidanceCollisionWeight * penalty
		}

		return cost
	}

	// Standing still is always possible
	zero := math.Vector{}
	best, bestCost := zero, cost(zero, wanted(zero))
	consider := func(direction math.Vector, extraCost float32) {
		for _, factor := range avoidanceSpeedFactors {
			candidate := direction.Muls(preferred.Len() * factor)

			// A velocity that costs as much as the best without a collision is not better with
			// one, so when to collide is asked only of the ones that could win.
			wantedCost := wanted(candidate)
			if wantedCost+extraCost >= bestCost {
				continue
			}

			if candidateCost := cost(candidate, wantedCost) + extraCost; candidateCost < bestCost {
				best, bestCost = candidate, candidateCost
			}
		}
	}

	direction := preferred.Normalize()
	consider(direction, 0)

	if sidestep {
		for _, angle := range avoidanceAngles {
			for _, side := range []float32{+1, -1} {
				// With y pointing down, a positive rotation turns to the right
				turned := direction.Rotate(side * angle)

				if !walkable(position.Add(turned.Muls(avoidanceLookahead/2))) || !walkable(position.Add(turned.Muls(avoidanceLookahead))) {
					continue
				}

				extraCost := float32(0)
				if side < 0 {
					extraCost = avoidanceLeftCost
				}
				consider(turned, extraCost)
			}
		}
	}

	return best
}

// withinReach returns the scientists that an npc at a position could come within
// avoidanceRadius of inside avoidanceHorizonMs, moving no faster than the given speed, in
// the order of their ids. They are kept in space of the system's, so the slice is good
// until it is asked again.
//
// A collision later than the horizon weighs nothing with whoever asks for one (avoid, and
// the blocker of an npc), so the scientists left out change no answer: they only spare
// working out, for every velocity an npc weighs, when it would meet a body across the base.
// Two bodies close at no more than the sum of their speeds, which is what the distance is
// held against, with a little over for the rounding of it.
//
// The crowd is asked for the bodies as far off as the fastest of them could be and still
// be in reach, and each of those is then held to how fast it is itself going.
func (s *npcMovementSystem) withinReach(npc entity.Entity, position math.Vector, speed float32) []avoidanceNeighbor {
	s.reach = s.reach[:0]

	for _, neighbor := range s.crowd.around(npc, position, reachLimit(speed, s.crowd.fastest)) {
		limit := reachLimit(speed, neighbor.Velocity.Len())
		offset := neighbor.Position.Sub(position)

		if offset.Dot(offset) <= limit*limit {
			s.reach = append(s.reach, neighbor)
		}
	}

	return s.reach
}

// reachLimit returns how far apart two bodies moving at the given speeds can be and still
// come within avoidanceRadius of each other inside avoidanceHorizonMs. It grows with either
// speed.
func reachLimit(speed, otherSpeed float32) float32 {
	return (avoidanceRadius+(speed+otherSpeed)*avoidanceHorizonMs)*1.01 + 1
}

// approach is what is worked out of an npc and one neighbor that does not depend on the
// velocity the npc is asked to go at. avoid asks of about fifty velocities, and each would
// otherwise work these out again.
type approach struct {
	offset   math.Vector // from the npc to the neighbor
	velocity math.Vector // of the neighbor

	// gap is how far the centers are apart, squared, less avoidanceRadius squared: it is
	// not positive for bodies that are already as close as the radius.
	gap float32

	// distance is how far apart the centers are. It is worked out only for a gap that is not
	// positive, the one case that uses it.
	distance float32
}

// approachesTo appends an approach for each neighbor of an npc at a position, in the order
// of the neighbors.
func approachesTo(approaches []approach, position math.Vector, neighbors []avoidanceNeighbor) []approach {
	for _, neighbor := range neighbors {
		offset := neighbor.Position.Sub(position)
		a := approach{
			offset:   offset,
			velocity: neighbor.Velocity,
			gap:      offset.Dot(offset) - avoidanceRadius*avoidanceRadius,
		}
		if a.gap <= 0 {
			a.distance = offset.Len()
		}

		approaches = append(approaches, a)
	}

	return approaches
}

// firstApproach returns the time in milliseconds until a body moving at a velocity from where
// the approaches were worked out (approachesTo) first comes within avoidanceRadius of a
// neighbor, each of which keeps the velocity it has now, along with the index of that
// neighbor. It returns +Inf and -1 if that never happens.
//
// A body that is already that close to a neighbor instead collides when the two touch, which
// happens only if they are getting closer. An npc that has stopped for a neighbor is about
// this close to it, and should stay stopped however the neighbor shuffles about.
func firstApproach(approaches []approach, velocity math.Vector) (float32, int) {
	earliest, first := float32(stdmath.Inf(1)), -1

	for i := range approaches {
		a := &approaches[i]
		relative := velocity.Sub(a.velocity)

		// A body coming to rest has a velocity that shrinks toward zero without reaching it.
		// Two bodies with next to no velocity relative to one another are not going to meet.
		speed := relative.Dot(relative)
		if speed < avoidanceMinRelativeSpeed*avoidanceMinRelativeSpeed {
			continue
		}

		// approach is positive when the gap between the two is closing
		approach := a.offset.Dot(relative)
		if approach <= 0 {
			continue
		}

		var t float32
		if a.gap <= 0 {
			t = max(0, a.distance-avoidanceContactRadius) / (approach / a.distance)
		} else {
			discriminant := approach*approach - speed*a.gap
			if discriminant < 0 {
				continue
			}

			t = (approach - math.Sqrt32(discriminant)) / speed
		}

		if t < earliest {
			earliest, first = t, i
		}
	}

	return earliest, first
}
