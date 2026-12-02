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
// The preferred velocity is the one the npc is steered toward, and referenceSpeed its usual
// magnitude. A body settles at cruiseFactor of the velocity it is steered toward, so that is
// the fraction of each velocity used to predict where the npc will be.
func avoid(
	position, velocity, preferred math.Vector,
	neighbors []avoidanceNeighbor,
	walkable func(point math.Vector) bool,
	sidestep bool,
	referenceSpeed, cruiseFactor float32,
) math.Vector {
	if timeToCollision(position, preferred.Muls(cruiseFactor), neighbors) >= avoidanceHorizonMs {
		return preferred
	}

	cost := func(candidate math.Vector) float32 {
		cost := avoidancePreferredWeight * candidate.Sub(preferred).Len() / referenceSpeed
		cost += avoidanceCurrentWeight * candidate.Muls(cruiseFactor).Sub(velocity).Len() / referenceSpeed

		if t := timeToCollision(position, candidate.Muls(cruiseFactor), neighbors); t < avoidanceHorizonMs {
			penalty := float32(avoidanceMaxCollision)
			if t >= avoidanceMinTimeMs {
				penalty = min(penalty, avoidanceHorizonMs/t-1)
			}
			cost += avoidanceCollisionWeight * penalty
		}

		return cost
	}

	// Standing still is always possible
	best, bestCost := math.Vector{}, cost(math.Vector{})
	consider := func(direction math.Vector, extraCost float32) {
		for _, factor := range avoidanceSpeedFactors {
			candidate := direction.Muls(preferred.Len() * factor)
			if candidateCost := cost(candidate) + extraCost; candidateCost < bestCost {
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

// timeToCollision returns the time in milliseconds until a body moving from a position at a
// velocity first comes within avoidanceRadius of a neighbor, each of which keeps the velocity
// it has now. It returns +Inf if that never happens.
//
// A body that is already that close to a neighbor instead collides when the two touch, which
// happens only if they are getting closer. An npc that has stopped for a neighbor is about
// this close to it, and should stay stopped however the neighbor shuffles about.
func timeToCollision(position, velocity math.Vector, neighbors []avoidanceNeighbor) float32 {
	earliest, _ := firstCollision(position, velocity, neighbors)
	return earliest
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

// firstCollision returns the time to collision along with the index of the neighbor collided
// with. The index is -1 if there is no collision.
func firstCollision(position, velocity math.Vector, neighbors []avoidanceNeighbor) (float32, int) {
	earliest, first := float32(stdmath.Inf(1)), -1
	consider := func(t float32, i int) {
		if t < earliest {
			earliest, first = t, i
		}
	}

	for i, neighbor := range neighbors {
		offset := neighbor.Position.Sub(position)
		relative := velocity.Sub(neighbor.Velocity)

		// A body coming to rest has a velocity that shrinks toward zero without reaching it.
		// Two bodies with next to no velocity relative to one another are not going to meet.
		speed := relative.Dot(relative)
		if speed < avoidanceMinRelativeSpeed*avoidanceMinRelativeSpeed {
			continue
		}

		// approach is positive when the gap between the two is closing
		approach := offset.Dot(relative)
		if approach <= 0 {
			continue
		}

		gap := offset.Dot(offset) - avoidanceRadius*avoidanceRadius
		if gap <= 0 {
			distance := offset.Len()
			consider(max(0, distance-avoidanceContactRadius)/(approach/distance), i)
			continue
		}

		discriminant := approach*approach - speed*gap
		if discriminant < 0 {
			continue
		}

		consider((approach-math.Sqrt32(discriminant))/speed, i)
	}

	return earliest, first
}
