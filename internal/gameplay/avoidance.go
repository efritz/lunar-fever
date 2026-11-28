package gameplay

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// NpcBehavior is how an npc deals with the bodies in its way. It is chosen for each npc by
// whatever decides what that npc is doing, and may change at any time.
type NpcBehavior int

const (
	// NpcBehaviorReroute steps around other bodies. When one blocks its way for longer than
	// its patience it looks for another way to its target, and waits if there is none.
	NpcBehaviorReroute NpcBehavior = iota

	// NpcBehaviorWait steps around other bodies, and stops short of one it cannot get around
	// for as long as that body is in its way.
	NpcBehaviorWait

	// NpcBehaviorHold stays on its line. It stops short of a body in its way instead of
	// stepping around it.
	NpcBehaviorHold

	// NpcBehaviorShove ignores other bodies and walks into them.
	NpcBehaviorShove
)

// Letter returns the letter that identifies the behavior on an npc's badge.
func (b NpcBehavior) Letter() string {
	switch b {
	case NpcBehaviorWait:
		return "W"
	case NpcBehaviorHold:
		return "H"
	case NpcBehaviorShove:
		return "S"
	default:
		return "R"
	}
}

// Color returns the color of an npc's badge: blue for one that finds another way around a
// body, green for one that waits for it, amber for one that stays on its line, and red for
// one that walks into it.
func (b NpcBehavior) Color() rendering.Color {
	switch b {
	case NpcBehaviorWait:
		return rendering.Color{R: 0.35, G: 0.9, B: 0.4, A: 1}
	case NpcBehaviorHold:
		return rendering.Color{R: 1, G: 0.75, B: 0.1, A: 1}
	case NpcBehaviorShove:
		return rendering.Color{R: 1, G: 0.3, B: 0.25, A: 1}
	default:
		return rendering.Color{R: 0.45, G: 0.75, B: 1, A: 1}
	}
}

// behaviorBadgeSize is the width and height of the badge drawn on an npc.
const behaviorBadgeSize = float32(14)

// behaviorBadgePosition returns the top left corner of the badge of an npc at the given
// position. The badge sits on the top right corner of the sprite and does not turn with it.
func behaviorBadgePosition(position math.Vector) (x, y float32) {
	return position.X + 10, position.Y - 24
}

// avoidanceNeighbor is a body that an npc should not walk into.
type avoidanceNeighbor struct {
	Entity   entity.Entity
	Position math.Vector
	Velocity math.Vector
}

const (
	// avoidanceRadius is how close the centers of two bodies may come. Two scientists touch
	// when their centers are between 48 and 52 units apart, depending on how they are turned.
	avoidanceRadius = 2*maps.AgentRadius + 4

	// avoidanceContactRadius is how close the centers of two bodies are when they touch
	// whichever way they are turned.
	avoidanceContactRadius = 2*maps.AgentRadius - 4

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
				penalty = math.Min(penalty, avoidanceHorizonMs/t-1)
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
				sin, cos := math.Sin32(side*angle), math.Cos32(side*angle)
				turned := math.Vector{X: direction.X*cos - direction.Y*sin, Y: direction.X*sin + direction.Y*cos}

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
			consider(math.Max(0, distance-avoidanceContactRadius)/(approach/distance), i)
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
