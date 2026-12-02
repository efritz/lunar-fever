package npc

import (
	"cmp"
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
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
func (s *npcMovementSystem) destination(npc entity.Entity, position, target math.Vector) math.Vector {
	anchor, ok := s.Mesh().ClosestPoint(target)
	if !ok {
		return target
	}

	// The places already spoken for
	var taken []math.Vector
	for _, other := range s.NpcCollection.Entities() {
		if component, ok := s.PathfindingComponentManager.GetComponent(other); ok && other != npc && component.Target != nil && component.destination.position != nil {
			taken = append(taken, *component.destination.position)
		}
	}

	// Every place looked at below is within the rings of the anchor, so a body standing
	// further from the anchor than the rings and the spacing takes none of them.
	for _, neighbor := range s.crowd.around(npc, anchor, float32(destinationRings+1)*destinationSpacing) {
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
	slices.SortStableFunc(candidates, func(a, b candidate) int { return cmp.Compare(a.cost, b.cost) })

	triangles := s.Mesh().Within(anchor, float32(destinationRings+1)*destinationSpacing, nil)

	for _, candidate := range candidates {
		point := candidate.point
		if !free(point) || !navmesh.OnMesh(triangles, point) || !navmesh.Roomy(triangles, point) {
			continue
		}

		if length, ok := s.Mesh().Walk(anchor, point, nil); ok && length <= destinationDetourFactor*point.Sub(anchor).Len()+destinationDetourSlack {
			return point
		}
	}

	// Nowhere near the target is free; go as close to it as the bodies there allow
	return anchor
}

// destinationOccupied returns true if a body with nowhere to go, other than the npc's own,
// is standing where the npc is walking to.
func (s *npcMovementSystem) destinationOccupied(npc entity.Entity, destination math.Vector) bool {
	for _, neighbor := range s.crowd.around(npc, destination, destinationOccupiedRadius) {
		if neighbor.Position.Sub(destination).Len() < destinationOccupiedRadius && s.standing(neighbor) {
			return true
		}
	}

	return false
}

// standing returns true if a body is at rest and is not an npc on its way somewhere.
func (s *npcMovementSystem) standing(neighbor avoidanceNeighbor) bool {
	if neighbor.Velocity.Len() >= constants.RestingSpeed {
		return false
	}

	component, ok := s.PathfindingComponentManager.GetComponent(neighbor.Entity)
	return !ok || (component.Target == nil && component.stepAside.position == nil)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}
