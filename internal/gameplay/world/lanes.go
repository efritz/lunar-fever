package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
)

const (
	// laneRequestDistance is how far along its path from the mouth of a lane an npc claims
	// the lane for the way it is going.
	laneRequestDistance = float32(160)

	// backOutDelayMs is how long an npc in a lane stays stopped by one coming the other way
	// before one of the two backs out.
	backOutDelayMs = int64(500)

	// standoffDelayMs is how long two npcs in the open stay stopped by each other before one
	// of them gets out of the way.
	standoffDelayMs = int64(1000)

	// laneStandoff is how far short of the mouth of a lane an npc waits while npcs are
	// coming through the other way, so that they have room to get out past it.
	laneStandoff = float32(96)

	// lanePointTolerance is how far apart two ends of a lane may be and still be the same.
	lanePointTolerance = float32(16)
)

// laneHolder is an npc that is in a lane or about to go into it.
type laneHolder struct {
	position math.Vector
	leg      navmesh.LaneLeg
	inside   bool  // false while the npc is still on its way to the lane
	frame    int64 // the last update on which the npc was in or about to go into the lane
}

// laneReservations keeps track of which npcs are using each lane, so that an npc does not go
// into a lane that others are coming through the other way.
type laneReservations struct {
	holders map[int]map[entity.Entity]laneHolder
	frame   int64
}

func newLaneReservations() *laneReservations {
	return &laneReservations{holders: map[int]map[entity.Entity]laneHolder{}}
}

// advance begins a new update. An npc that did not claim a lane during the last one no
// longer holds it.
func (r *laneReservations) advance() {
	r.frame++
	for _, holders := range r.holders {
		for npc, holder := range holders {
			if holder.frame < r.frame-1 {
				delete(holders, npc)
			}
		}
	}
}

// holds returns true if an npc claimed a lane on this update or the last.
func (r *laneReservations) holds(npc entity.Entity, lane int) bool {
	_, ok := r.holders[lane][npc]
	return ok
}

// claim records that an npc is in the lanes of a crossing or about to go into them.
func (r *laneReservations) claim(npc entity.Entity, position math.Vector, crossing navmesh.LaneCrossing) {
	for i, leg := range crossing.Legs {
		holders, ok := r.holders[leg.Lane]
		if !ok {
			holders = map[entity.Entity]laneHolder{}
			r.holders[leg.Lane] = holders
		}

		// Remember where an npc that is now inside the lane came in
		if previous, ok := holders[npc]; ok && !leg.Enters {
			leg.Enters, leg.In = previous.leg.Enters, previous.leg.In
		}

		holders[npc] = laneHolder{position: position, leg: leg, inside: crossing.Inside && i == 0, frame: r.frame}
	}
}

// retreat returns how far an npc in a lane is from where it came into it. The flag is false
// if the npc does not hold the lane or was in it from the start.
func (r *laneReservations) retreat(npc entity.Entity, lane int, position math.Vector) (float32, bool) {
	holder, ok := r.holders[lane][npc]
	if !ok || !holder.leg.Enters {
		return 0, false
	}

	return holder.leg.In.Sub(position).Len(), true
}

func sameLanePoint(a, b math.Vector) bool {
	return a.Sub(b).Len() <= lanePointTolerance
}

// ahead returns the closest npc that is on its way into the first lane of a crossing by the
// same end and has not gone in yet. The flag is false if there is none. Only the holders
// that the given function accepts count.
func (r *laneReservations) ahead(npc entity.Entity, position math.Vector, crossing navmesh.LaneCrossing, counts func(entity.Entity) bool) (entity.Entity, bool) {
	var closest entity.Entity
	closestDistance, found := float32(0), false

	leg := crossing.Legs[0]
	for other, holder := range r.holders[leg.Lane] { //nolint:simulation_determinism // picks the closest, and the lower id of two equally close
		if other == npc || holder.inside || !holder.leg.Enters || !leg.Enters || !sameLanePoint(holder.leg.In, leg.In) || !counts(other) {
			continue
		}

		if distance := holder.position.Sub(position).Len(); !found || distance < closestDistance || (distance == closestDistance && other.ID < closest.ID) {
			closest, closestDistance, found = other, distance, true
		}
	}

	return closest, found
}

// opposing returns the closest npc holding a lane that an npc making the given crossing
// would meet head on. The flag is false if there is none. Only the holders that the given
// function accepts count.
func (r *laneReservations) opposing(npc entity.Entity, position math.Vector, crossing navmesh.LaneCrossing, counts func(entity.Entity) bool) (entity.Entity, bool) {
	same := sameLanePoint

	var closest entity.Entity
	closestDistance, found := float32(0), false

	for _, leg := range crossing.Legs {
		for other, holder := range r.holders[leg.Lane] { //nolint:simulation_determinism // picks the closest, and the lower id of two equally close
			if other == npc || !counts(other) {
				continue
			}

			// Two npcs meet if one is leaving where the other comes in, or if they are
			// leaving by different ends
			meets := holder.leg.Leaves && leg.Enters && same(holder.leg.Out, leg.In)
			meets = meets || (holder.leg.Enters && leg.Leaves && same(leg.Out, holder.leg.In))
			meets = meets || (holder.leg.Leaves && leg.Leaves && !same(holder.leg.Out, leg.Out))
			if !meets {
				continue
			}

			if distance := holder.position.Sub(position).Len(); !found || distance < closestDistance || (distance == closestDistance && other.ID < closest.ID) {
				closest, closestDistance, found = other, distance, true
			}
		}
	}

	return closest, found
}
