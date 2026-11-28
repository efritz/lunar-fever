package gameplay

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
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

	// A place is roomy enough to stand in if the mesh extends stepAsideRoom from it in at
	// least minStepAsideRoomDirections of eight directions. This rules out one-tile corridors,
	// where an npc would be in the way of the next one to come through.
	stepAsideRoom              = float32(24)
	minStepAsideRoomDirections = 3
)

var (
	stepAsideRingRadii      = []float32{64, 96, 128, 192, 256, 384}
	stepAsideRingDirections = 16
)

// stepsAside returns true if an npc with the given behavior moves out of the way of another
// npc when it has nowhere to go itself.
func (b NpcBehavior) stepsAside() bool {
	return b == NpcBehaviorReroute || b == NpcBehaviorWait
}

// askers returns, for each body that has stopped an npc for long enough to be asked to move,
// the npc that it has stopped for the longest.
func (s *npcMovementSystem) askers() map[entity.Entity]entity.Entity {
	askers := map[entity.Entity]entity.Entity{}
	longest := map[entity.Entity]int64{}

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
func (s *npcMovementSystem) stepAsidePoint(position math.Vector, asker entity.Entity, neighbors []avoidanceNeighbor) (math.Vector, bool) {
	askerPhysics, ok := s.PhysicsComponentManager.GetComponent(asker)
	if !ok {
		return math.Vector{}, false
	}
	askerPathfinding, ok := s.PathfindingComponentManager.GetComponent(asker)
	if !ok {
		return math.Vector{}, false
	}

	// The part of the other npc's path to keep clear of
	path := []math.Vector{askerPhysics.Body.Position}
	remaining := stepAsidePathLength
	for _, waypoint := range askerPathfinding.Waypoints {
		leg := waypoint.Sub(path[len(path)-1])
		if length := leg.Len(); length > remaining {
			path = append(path, path[len(path)-1].Add(leg.Muls(remaining/length)))
			break
		} else {
			remaining -= length
		}

		path = append(path, waypoint)
	}
	if len(path) < 2 {
		return math.Vector{}, false
	}

	clearance := func(point math.Vector) float32 {
		clearance := float32(stdmath.MaxFloat32)
		for i := 1; i < len(path); i++ {
			clearance = math.Min(clearance, pointToSegmentDistance(point, path[i-1], path[i]))
		}

		return clearance
	}

	var triangles []maps.Bound
	for _, room := range s.Base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) == 3 && pointToTriangleDistance(position, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= maxStepAsideDistance {
				triangles = append(triangles, bound)
			}
		}
	}

	onMesh := func(point math.Vector) bool {
		for _, bound := range triangles {
			if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= walkableTolerance {
				return true
			}
		}

		return false
	}

	roomy := func(point math.Vector) bool {
		directions := 0
		for i := 0; i < 8; i++ {
			angle := float32(i) * stdmath.Pi / 4
			if onMesh(point.Add(math.Vector{X: math.Cos32(angle), Y: math.Sin32(angle)}.Muls(stepAsideRoom))) {
				directions++
			}
		}

		return directions >= minStepAsideRoomDirections
	}

	// Look around the npc, and at the corners and middles of the triangles near it
	var candidates []math.Vector
	for _, radius := range stepAsideRingRadii {
		for i := 0; i < stepAsideRingDirections; i++ {
			angle := float32(i) * 2 * stdmath.Pi / float32(stepAsideRingDirections)
			candidates = append(candidates, position.Add(math.Vector{X: math.Cos32(angle), Y: math.Sin32(angle)}.Muls(radius)))
		}
	}
	for _, bound := range triangles {
		candidates = append(candidates, bound.Vertices...)
		candidates = append(candidates, bound.Vertices[0].Add(bound.Vertices[1]).Add(bound.Vertices[2]).Divs(3))
	}

	// The npc cannot get past the one it has stopped
	blocked := []blockedSpot{{position: askerPhysics.Body.Position, reach: avoidanceRadius}}

	best, bestCost, found := math.Vector{}, float32(0), false

candidates:
	for _, candidate := range candidates {
		distance := candidate.Sub(position).Len()
		if distance < stepAsideArrivalRadius || distance > maxStepAsideDistance {
			continue
		}

		// Walking there costs at least the straight line distance
		pathClearance := clearance(candidate)
		clearanceCost := stepAsideClearanceCost * math.Max(0, stepAsideClearance-pathClearance)
		if pathClearance < minStepAsideClearance || (found && distance+clearanceCost >= bestCost) {
			continue
		}

		for _, neighbor := range neighbors {
			if neighbor.Position.Sub(candidate).Len() < avoidanceRadius+4 {
				continue candidates
			}
		}

		if !onMesh(candidate) || !roomy(candidate) {
			continue
		}

		waypoints, _, ok := s.plan(position, candidate, blocked)
		if !ok {
			continue
		}

		length := float32(0)
		from := position
		for _, waypoint := range waypoints {
			length += waypoint.Sub(from).Len()
			from = waypoint
		}

		// The mesh may not reach all the way to the place
		if from.Sub(candidate).Len() > 1 || length > maxStepAsideLength {
			continue
		}

		if cost := length + clearanceCost; !found || cost < bestCost {
			best, bestCost, found = candidate, cost, true
		}
	}

	return best, found
}
