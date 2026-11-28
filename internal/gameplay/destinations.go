package gameplay

import (
	stdmath "math"
	"sort"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

const (
	// destinationSpacing is how far apart the places that npcs walk to are kept, and how far
	// they are kept from bodies standing about with nowhere to go.
	destinationSpacing = avoidanceRadius + 8

	// destinationRings is how many rings of places around a target an npc considers when the
	// target itself is taken.
	destinationRings = 5

	// destinationOccupiedRadius is how close to an npc's destination a body with nowhere to
	// go may stand before the npc chooses another.
	destinationOccupiedRadius = float32(48)

	// destinationCooldownMs is how long an npc keeps a destination before it checks whether
	// a body has come to stand there.
	destinationCooldownMs = int64(500)

	// A place near a target is part of the same area if the walk between the two is no
	// longer than destinationDetourFactor times the straight line plus destinationDetourSlack.
	// This rules out a place on the far side of a wall.
	destinationDetourFactor = float32(1.5)
	destinationDetourSlack  = float32(32)

	// destinationWalkCost is how much further from the target, per unit, an npc will stand
	// to walk one unit less.
	destinationWalkCost = float32(0.2)
)

// destination returns where an npc sent to a target should walk to: the target, or the closest
// place to it that no other npc is walking to and no idle body is standing on. Several npcs
// sent to one target spread out around it instead of crowding onto a point that only one of
// them can reach.
func (s *npcMovementSystem) destination(npc entity.Entity, position, target math.Vector, neighbors []avoidanceNeighbor) math.Vector {
	anchor, ok := s.closestMeshPoint(target)
	if !ok {
		return target
	}

	// The places already spoken for
	var taken []math.Vector
	for _, other := range s.NpcCollection.Entities() {
		if component, ok := s.PathfindingComponentManager.GetComponent(other); ok && other != npc && component.Target != nil && component.destination != nil {
			taken = append(taken, *component.destination)
		}
	}
	for _, neighbor := range neighbors {
		if s.standing(neighbor) {
			taken = append(taken, neighbor.Position)
		}
	}

	free := func(point math.Vector) bool {
		for _, other := range taken {
			if other.Sub(point).Len() < destinationSpacing {
				return false
			}
		}

		return true
	}

	if free(anchor) {
		return anchor
	}

	// Look at the points of a hexagonal grid around the target, nearest first. Among points
	// about as close to the target, prefer the one that is the shorter walk.
	type candidate struct {
		point math.Vector
		cost  float32
	}
	var candidates []candidate
	for q := -destinationRings; q <= destinationRings; q++ {
		for r := -destinationRings; r <= destinationRings; r++ {
			if (q == 0 && r == 0) || max(abs(q), abs(r), abs(q+r)) > destinationRings {
				continue
			}

			point := anchor.Add(math.Vector{
				X: destinationSpacing * (float32(q) + float32(r)/2),
				Y: destinationSpacing * float32(r) * float32(stdmath.Sqrt(3)/2),
			})
			candidates = append(candidates, candidate{point, point.Sub(anchor).Len() + destinationWalkCost*point.Sub(position).Len()})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].cost < candidates[j].cost })

	triangles := s.trianglesWithin(anchor, float32(destinationRings+1)*destinationSpacing)

	for _, candidate := range candidates {
		point := candidate.point
		if !free(point) || !onMesh(triangles, point) || !roomy(triangles, point) {
			continue
		}

		waypoints, _, ok := s.plan(anchor, point, nil)
		if !ok {
			continue
		}

		length, from := float32(0), anchor
		for _, waypoint := range waypoints {
			length += waypoint.Sub(from).Len()
			from = waypoint
		}

		if from.Sub(point).Len() <= 1 && length <= destinationDetourFactor*point.Sub(anchor).Len()+destinationDetourSlack {
			return point
		}
	}

	// Nowhere near the target is free; go as close to it as the bodies there allow
	return anchor
}

// destinationOccupied returns true if a body with nowhere to go is standing where an npc is
// walking to.
func (s *npcMovementSystem) destinationOccupied(destination math.Vector, neighbors []avoidanceNeighbor) bool {
	for _, neighbor := range neighbors {
		if neighbor.Position.Sub(destination).Len() < destinationOccupiedRadius && s.standing(neighbor) {
			return true
		}
	}

	return false
}

// standing returns true if a body is at rest and is not an npc on its way somewhere.
func (s *npcMovementSystem) standing(neighbor avoidanceNeighbor) bool {
	if neighbor.Velocity.Len() >= restingSpeed {
		return false
	}

	component, ok := s.PathfindingComponentManager.GetComponent(neighbor.Entity)
	return !ok || (component.Target == nil && component.stepAside == nil)
}

// closestMeshPoint returns the point of the navigation mesh closest to the given point. The
// flag is false if there is no mesh.
func (s *npcMovementSystem) closestMeshPoint(point math.Vector) (math.Vector, bool) {
	closest, closestDistance, found := math.Vector{}, float32(0), false
	for _, room := range s.Base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) != 3 {
				continue
			}

			candidate := closestPointOnTriangle(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2])
			if distance := candidate.Sub(point).Len(); !found || distance < closestDistance {
				closest, closestDistance, found = candidate, distance, true
			}
		}
	}

	return closest, found
}

// trianglesWithin returns the triangles of the navigation mesh within a distance of a point.
func (s *npcMovementSystem) trianglesWithin(point math.Vector, distance float32) []maps.Bound {
	var triangles []maps.Bound
	for _, room := range s.Base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) == 3 && pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= distance {
				triangles = append(triangles, bound)
			}
		}
	}

	return triangles
}

// onMesh returns true if a point is on one of the given triangles of the navigation mesh.
func onMesh(triangles []maps.Bound, point math.Vector) bool {
	for _, bound := range triangles {
		if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= walkableTolerance {
			return true
		}
	}

	return false
}

// roomy returns true if a point is somewhere an npc can stand without being in the way of
// everything that passes: the mesh extends standingRoom from it in at least
// minStandingRoomDirections of eight directions. This rules out one-tile corridors and
// doorways.
func roomy(triangles []maps.Bound, point math.Vector) bool {
	directions := 0
	for i := 0; i < 8; i++ {
		angle := float32(i) * stdmath.Pi / 4
		if onMesh(triangles, point.Add(math.Vector{X: math.Cos32(angle), Y: math.Sin32(angle)}.Muls(standingRoom))) {
			directions++
		}
	}

	return directions >= minStandingRoomDirections
}

const (
	standingRoom              = float32(24)
	minStandingRoomDirections = 3
)

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}
