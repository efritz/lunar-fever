package npc

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

const (
	// stepAsideDelayMs is how long an npc must have been stopped by an npc with nowhere to go
	// before that npc moves out of its way.
	stepAsideDelayMs = int64(300)

	// stepAsideCooldownMs is how long an npc waits after choosing a place to step aside to,
	// or failing to find one, before it looks for another.
	stepAsideCooldownMs = int64(1000)

	// stepAsideArrivalRadius is how close an npc gets to the place it is stepping aside to.
	stepAsideArrivalRadius = float32(12)

	// An npc steps aside to a place at least minStepAsideClearance from the path of the npc
	// it is making way for, and prefers one stepAsideClearance from it. It looks no further
	// than maxStepAsideDistance in a straight line and maxStepAsideLength on foot.
	minStepAsideClearance = float32(44)
	stepAsideClearance    = avoidanceRadius + 16
	maxStepAsideDistance  = float32(448)
	maxStepAsideLength    = float32(640)

	// stepAsideClearanceCost is how many units an npc will walk to stand one unit further
	// from the path it is making way for, up to stepAsideClearance.
	stepAsideClearanceCost = float32(4)

	// stepAsidePathLength is how much of a path an npc making way for it keeps clear of.
	stepAsidePathLength = float32(480)
)

var (
	stepAsideRingRadii      = []float32{64, 96, 128, 192, 256, 384}
	stepAsideRingDirections = 16
)

// askers returns, for each body that has stopped an npc for long enough to be asked to move,
// the npc that it has stopped for the longest. The map is the system's, and holds what it
// does until the next call.
func (s *npcMovementSystem) askers() map[entity.Entity]entity.Entity {
	if s.asked == nil {
		s.asked = map[entity.Entity]entity.Entity{}
		s.askedFor = map[entity.Entity]int64{}
	}

	askers, longest := s.asked, s.askedFor
	clear(askers)
	clear(longest)

	for _, npc := range s.NpcCollection.Entities() {
		component, ok := s.PathfindingComponentManager.GetComponent(npc)
		if !ok || component.BlockedMs < stepAsideDelayMs {
			continue
		}

		if component.BlockedMs > longest[component.BlockedBy] {
			askers[component.BlockedBy] = npc
			longest[component.BlockedBy] = component.BlockedMs
		}
	}

	return askers
}

// stepAsidePoint returns a place for an npc to stand that is out of the way of the npc it
// has stopped. It is the place that costs the least to walk to among those that are clear of
// the other npc's path and of every other body, and that the npc can reach without passing
// the other npc.
func (s *npcMovementSystem) stepAsidePoint(npc entity.Entity, position math.Vector, asker entity.Entity) (math.Vector, bool) {
	askerPhysics, ok := s.PhysicsComponentManager.GetComponent(asker)
	if !ok {
		return math.Vector{}, false
	}
	askerPathfinding, ok := s.PathfindingComponentManager.GetComponent(asker)
	if !ok {
		return math.Vector{}, false
	}

	// The part of the other npc's path to keep clear of
	if len(askerPathfinding.Waypoints) == 0 {
		return math.Vector{}, false
	}
	start := askerPhysics.Body.Position
	ahead := math.TruncatePath(append([]math.Vector{start}, askerPathfinding.Waypoints...), stepAsidePathLength)
	path := append([]math.Vector{start}, ahead...)

	clearance := func(point math.Vector) float32 {
		return math.DistanceToPath(point, path)
	}

	triangles := s.Mesh().Within(position, maxStepAsideDistance, nil)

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

	// The npc cannot get past the one it has stopped
	blocked := []navmesh.Obstruction{{Position: askerPhysics.Body.Position, Reach: avoidanceRadius}}

	// No place further than maxStepAsideDistance is looked at, so the bodies that could be
	// standing on one are no further than that and the room a body takes.
	neighbors := s.crowd.around(npc, position, maxStepAsideDistance+avoidanceRadius+4)

	best, bestCost, found := math.Vector{}, float32(0), false

candidates:
	for _, candidate := range candidates {
		distance := candidate.Sub(position).Len()
		if distance < stepAsideArrivalRadius || distance > maxStepAsideDistance {
			continue
		}

		// Walking there costs at least the straight line distance
		pathClearance := clearance(candidate)
		clearanceCost := stepAsideClearanceCost * max(0, stepAsideClearance-pathClearance)
		if pathClearance < minStepAsideClearance || (found && distance+clearanceCost >= bestCost) {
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
		if !ok || length > maxStepAsideLength {
			continue
		}

		if cost := length + clearanceCost; !found || cost < bestCost {
			best, bestCost, found = candidate, cost, true
		}
	}

	return best, found
}

// beginStepAside looks for a spot out of the way of another npc for this one to walk to
// from the next update on. Whether or not there is one, the npc does not look again until
// its cooldown has run out.
func (u *npcUpdate) beginStepAside(asker entity.Entity, forLane bool) {
	if point, ok := u.s.stepAsidePoint(u.entity, u.position, asker); ok {
		u.path.stepAside.position = &point
		if forLane {
			u.path.stepAside.forLane = true
		}
	}

	u.path.stepAside.cooldownMs = stepAsideCooldownMs
}
