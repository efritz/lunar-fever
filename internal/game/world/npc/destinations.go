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
)

// How close to a destination a body with nowhere to go takes it, how long a destination is
// kept, and what an npc trades of its walk to stand nearer the target are the world's
// DestinationsTuning.

// destination returns where an npc sent to a target should walk to: the target, or the closest
// place to it that no other npc is walking to and no idle body is standing on. Several npcs
// sent to one target spread out around it instead of crowding onto a point that only one of
// them can reach.
func (s *npcMovementSystem) destination(npc entity.Entity, position, target math.Vector) math.Vector {
	tuning := &s.Tuning.Destinations

	anchor, ok := s.Mesh().ClosestPoint(target)
	if !ok {
		return target
	}

	// Every place looked at below is within the rings of the anchor, so a place spoken for or
	// a body standing further from the anchor than the rings and the spacing takes none of
	// them, and is not kept: the crowd at one stop would otherwise be looked at once for
	// each place, by each npc sent there.
	reach := float32(destinationRings+1) * destinationSpacing

	// The places already spoken for
	taken := s.taken[:0]
	for _, other := range s.NpcCollection.Entities() {
		if component, ok := s.PathfindingComponentManager.GetComponent(other); ok && other != npc && component.Target != nil && component.destination.position != nil {
			if place := *component.destination.position; place.Sub(anchor).Len() < reach {
				taken = append(taken, place)
			}
		}
	}

	for _, neighbor := range s.crowd.around(npc, anchor, reach) {
		if s.standing(neighbor) {
			taken = append(taken, neighbor.Position)
		}
	}
	s.taken = taken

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
	candidates := s.candidates[:0]
	for q := -destinationRings; q <= destinationRings; q++ {
		for r := -destinationRings; r <= destinationRings; r++ {
			if (q == 0 && r == 0) || max(abs(q), abs(r), abs(q+r)) > destinationRings {
				continue
			}

			point := anchor.Add(math.Vector{
				X: destinationSpacing * (float32(q) + float32(r)/2),
				Y: destinationSpacing * float32(r) * float32(stdmath.Sqrt(3)/2),
			})
			candidates = append(candidates, destinationCandidate{point, point.Sub(anchor).Len() + tuning.WalkCost*point.Sub(position).Len()})
		}
	}
	s.candidates = candidates
	slices.SortStableFunc(candidates, func(a, b destinationCandidate) int { return cmp.Compare(a.cost, b.cost) })

	triangles := s.Mesh().Within(anchor, reach, s.rings[:0])
	s.rings = triangles

	for _, candidate := range candidates {
		point := candidate.point
		if !free(point) || !navmesh.OnMesh(triangles, point) || !navmesh.Roomy(triangles, point) {
			continue
		}

		if length, ok := s.Mesh().Walk(anchor, point, nil); ok && length <= tuning.DetourFactor*point.Sub(anchor).Len()+tuning.DetourSlack {
			return point
		}
	}

	// Nowhere near the target is free; go as close to it as the bodies there allow
	return anchor
}

// destinationCandidate is a place that an npc may be sent to instead of its target, and what
// it costs.
type destinationCandidate struct {
	point math.Vector
	cost  float32
}

// destinationOccupied returns true if a body with nowhere to go, other than the npc's own,
// is standing where the npc is walking to.
func (s *npcMovementSystem) destinationOccupied(npc entity.Entity, destination math.Vector) bool {
	radius := s.Tuning.Destinations.OccupiedRadius
	for _, neighbor := range s.crowd.around(npc, destination, radius) {
		if neighbor.Position.Sub(destination).Len() < radius && s.standing(neighbor) {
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
