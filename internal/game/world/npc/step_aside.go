package npc

import (
	"cmp"
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

// An npc steps aside to a place at least the minimum clearance of the world's StepAsideTuning
// from the path of the npc it is making way for, and prefers one stepAsideClearance from it,
// which is a body's room and a little more.
const stepAsideClearance = avoidanceRadius + 16

var (
	// The places an npc looks at around it, as rings of directions: the shape of what it
	// searches, and not a number to tune.
	stepAsideRingRadii      = []float32{64, 96, 128, 192, 256, 384}
	stepAsideRingDirections = 16
)

// askers returns, for each body that has stopped an npc for long enough to be asked to move,
// every npc that it has stopped, the one it has stopped for the longest first and then in the
// order of the npc collection. The map and its slices are the system's, and hold what they do
// until the next call; a body that stops nobody for long enough has no entry.
func (s *npcMovementSystem) askers() map[entity.Entity][]entity.Entity {
	if s.asked == nil {
		s.asked = map[entity.Entity][]entity.Entity{}
	}

	// The slices of the last update are kept for this one
	for _, body := range s.askedBodies {
		s.askerSlices = append(s.askerSlices, s.asked[body][:0])
		delete(s.asked, body)
	}
	s.askedBodies = s.askedBodies[:0]

	for _, npc := range s.NpcCollection.Entities() {
		component, ok := s.PathfindingComponentManager.GetComponent(npc)
		if !ok || component.BlockedMs < s.Tuning.StepAside.DelayMs {
			continue
		}

		askers, ok := s.asked[component.BlockedBy]
		if !ok {
			s.askedBodies = append(s.askedBodies, component.BlockedBy)
			if len(s.askerSlices) > 0 {
				askers = s.askerSlices[len(s.askerSlices)-1]
				s.askerSlices = s.askerSlices[:len(s.askerSlices)-1]
			}
		}
		s.asked[component.BlockedBy] = append(askers, npc)
	}

	for _, body := range s.askedBodies {
		if askers := s.asked[body]; len(askers) > 1 {
			slices.SortStableFunc(askers, func(a, b entity.Entity) int {
				return cmp.Compare(s.blockedMs(b), s.blockedMs(a))
			})
		}
	}

	return s.asked
}

// blockedMs returns how long an npc has been stopped.
func (s *npcMovementSystem) blockedMs(npc entity.Entity) int64 {
	if component, ok := s.PathfindingComponentManager.GetComponent(npc); ok {
		return component.BlockedMs
	}

	return 0
}

// stepAsidePoint returns a place for an npc to stand that is out of the way of the npcs it
// has stopped. It is the place that costs the least to walk to among those that are clear of
// the path of every one of them and of every other body, and that the npc can reach without
// passing any of them.
func (s *npcMovementSystem) stepAsidePoint(npc entity.Entity, position math.Vector, askers []entity.Entity) (math.Vector, bool) {
	tuning := &s.Tuning.StepAside

	// The parts of the paths of the askers to keep clear of, and where they stand: the npc
	// cannot get past them
	var paths [][]math.Vector
	var blocked []navmesh.Obstruction
	for _, asker := range askers {
		askerPhysics, ok := s.PhysicsComponentManager.GetComponent(asker)
		if !ok {
			continue
		}
		askerPathfinding, ok := s.PathfindingComponentManager.GetComponent(asker)
		if !ok || len(askerPathfinding.Waypoints) == 0 {
			continue
		}

		start := askerPhysics.Body.Position
		ahead := math.TruncatePath(append([]math.Vector{start}, askerPathfinding.Waypoints...), tuning.PathLength)
		paths = append(paths, append([]math.Vector{start}, ahead...))
		blocked = append(blocked, navmesh.Obstruction{Position: start, Reach: avoidanceRadius})
	}
	if len(paths) == 0 {
		return math.Vector{}, false
	}

	// How far a place is from the nearest of the paths
	clearance := func(point math.Vector) float32 {
		nearest := float32(stdmath.MaxFloat32)
		for _, path := range paths {
			nearest = min(nearest, math.DistanceToPath(point, path))
		}

		return nearest
	}

	triangles := s.Mesh().Within(position, tuning.MaxDistance, nil)

	// Look around the npc, and at the corners and middles of the triangles near it
	var candidates []math.Vector
	for _, radius := range stepAsideRingRadii {
		for i := range stepAsideRingDirections {
			angle := float32(i) * 2 * stdmath.Pi / float32(stepAsideRingDirections)
			candidates = append(candidates, position.Add(math.UnitVector(angle).Muls(radius)))
		}
	}
	for _, bound := range triangles {
		candidates = append(candidates, bound.Vertices...)
		candidates = append(candidates, math.Centroid(bound.Vertices))
	}

	// No place further than the maximum distance is looked at, so the bodies that could be
	// standing on one are no further than that and the room a body takes.
	neighbors := s.crowd.around(npc, position, tuning.MaxDistance+avoidanceRadius+4)

	best, bestCost, found := math.Vector{}, float32(0), false

candidates:
	for _, candidate := range candidates {
		distance := candidate.Sub(position).Len()
		if distance < tuning.ArrivalRadius || distance > tuning.MaxDistance {
			continue
		}

		// Walking there costs at least the straight line distance
		pathClearance := clearance(candidate)
		clearanceCost := tuning.ClearanceCost * max(0, stepAsideClearance-pathClearance)
		if pathClearance < tuning.MinClearance || (found && distance+clearanceCost >= bestCost) {
			continue
		}

		for _, neighbor := range neighbors {
			if neighbor.Position.Sub(candidate).Len() < avoidanceRadius+4 {
				continue candidates
			}
		}

		if !navmesh.OnMesh(triangles, candidate) || !navmesh.Roomy(triangles, candidate) {
			continue
		}

		// The mesh may not reach all the way to the place
		length, ok := s.Mesh().Walk(position, candidate, blocked)
		if !ok || length > tuning.MaxLength {
			continue
		}

		if cost := length + clearanceCost; !found || cost < bestCost {
			best, bestCost, found = candidate, cost, true
		}
	}

	return best, found
}

// beginStepAside looks for a spot out of the way of other npcs for this one to walk to
// from the next update on. Whether or not there is one, the npc does not look again until
// its cooldown has run out.
//
// A place clear of every asker is the one it walks to. Where there is none (an npc in the
// middle of a corridor with an asker at each end), it commits to the one asked longest, and
// goes on making way for that one alone until it has been three cooldowns, so that it walks
// out of the corridor one way and does not turn back toward the other at each cooldown.
func (u *npcUpdate) beginStepAside(askers []entity.Entity, forLane bool) {
	state := &u.path.stepAside
	tuning := &u.s.Tuning.StepAside

	point, ok := math.Vector{}, false
	if state.commitMs > 0 && slices.Contains(askers, state.committed) {
		point, ok = u.s.stepAsidePoint(u.entity, u.position, []entity.Entity{state.committed})
	} else {
		state.commitMs = 0

		point, ok = u.s.stepAsidePoint(u.entity, u.position, askers)
		if !ok && len(askers) > 1 {
			if point, ok = u.s.stepAsidePoint(u.entity, u.position, askers[:1]); ok {
				state.committed, state.commitMs = askers[0], tuning.CommitMs
			}
		}
	}

	if ok {
		state.position = &point
		if forLane {
			state.forLane = true
		}
	}

	state.cooldownMs = tuning.CooldownMs
}
