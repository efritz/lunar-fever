package npc

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// laneHolder is an npc that is in a lane or about to go into it.
type laneHolder struct {
	position math.Vector
	leg      navmesh.LaneLeg
	inside   bool  // false while the npc is still on its way to the lane
	frame    int64 // the last update on which the npc was in or about to go into the lane
}

// laneWaiter is an npc that is waiting short of a lane for others to come out of it.
type laneWaiter struct {
	position math.Vector
	leg      navmesh.LaneLeg
	waitedMs int64 // how long the npc has waited, in the milliseconds of the updates it has
	frame    int64 // the last update on which the npc waited
}

// laneReservations keeps track of which npcs are using each lane, so that an npc does not go
// into a lane that others are coming through the other way.
type laneReservations struct {
	holders map[int]map[entity.Entity]laneHolder

	// waiters are the npcs that wait for others to come out of a lane, which no one is
	// let past for ever (starved).
	waiters map[int]map[entity.Entity]laneWaiter

	// yielded is, for each npc that waits for a waiter that has waited long, how long it has
	// done so. It is let go after the fair time, so that no ring of npcs waiting for one
	// another can hold for ever.
	yielded map[entity.Entity]laneWaiter
	frame   int64

	// tuning is the world's, read on every call so that a change is seen at once.
	tuning *world.LanesTuning
}

func newLaneReservations(tuning *world.LanesTuning) *laneReservations {
	return &laneReservations{holders: map[int]map[entity.Entity]laneHolder{}, waiters: map[int]map[entity.Entity]laneWaiter{}, yielded: map[entity.Entity]laneWaiter{}, tuning: tuning}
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
	for npc, yielded := range r.yielded {
		if yielded.frame < r.frame-1 {
			delete(r.yielded, npc)
		}
	}
	for _, waiters := range r.waiters {
		for npc, waiter := range waiters {
			if waiter.frame < r.frame-1 {
				delete(waiters, npc)
			}
		}
	}
}

// yield records that an npc waited for the length of an update for another that has waited
// long, and reports whether it may go on waiting: it may for the fair time and no longer.
func (r *laneReservations) yield(npc entity.Entity, elapsedMs int64) bool {
	yielded := r.yielded[npc]
	if yielded.waitedMs >= r.tuning.FairAfterMs {
		return false
	}

	r.yielded[npc] = laneWaiter{waitedMs: yielded.waitedMs + elapsedMs, frame: r.frame}
	return true
}

// wait records that an npc waited for the length of an update short of the lanes of a
// crossing, and for how long it has waited in all.
func (r *laneReservations) wait(npc entity.Entity, position math.Vector, crossing navmesh.LaneCrossing, elapsedMs int64) {
	for _, leg := range crossing.Legs {
		waiters, ok := r.waiters[leg.Lane]
		if !ok {
			waiters = map[entity.Entity]laneWaiter{}
			r.waiters[leg.Lane] = waiters
		}

		waiters[npc] = laneWaiter{position: position, leg: leg, waitedMs: waiters[npc].waitedMs + elapsedMs, frame: r.frame}
	}
}

// done forgets that an npc waited for the lanes of a crossing: it is going into them.
func (r *laneReservations) done(npc entity.Entity, crossing navmesh.LaneCrossing) {
	for _, leg := range crossing.Legs {
		delete(r.waiters[leg.Lane], npc)
	}
}

// starved returns the npc that has waited longest, and more than the fair time, to go through
// a lane of a crossing the other way, if there is one, and has waited longer than the given
// npc has (or as long, and has the lower id). The npc does not go in while there is: that stops the
// stream of npcs that keeps a waiter out.
func (r *laneReservations) starved(npc entity.Entity, crossing navmesh.LaneCrossing) (entity.Entity, bool) {
	var longest entity.Entity
	longestMs, found := int64(0), false

	for _, leg := range crossing.Legs {
		mine := r.waiters[leg.Lane][npc].waitedMs
		for other, waiter := range r.waiters[leg.Lane] { //nolint:simulation_determinism // picks the longest wait, and the lower id of two equal
			if other == npc || waiter.waitedMs <= r.tuning.FairAfterMs || !r.meets(waiter.leg, leg) {
				continue
			}
			if waiter.waitedMs < mine || (waiter.waitedMs == mine && other.ID > npc.ID) {
				continue
			}

			if !found || waiter.waitedMs > longestMs || (waiter.waitedMs == longestMs && other.ID < longest.ID) {
				longest, longestMs, found = other, waiter.waitedMs, true
			}
		}
	}

	return longest, found
}

// meets returns true if an npc going through a lane the way of the first leg would meet one
// going the way of the second head on.
func (r *laneReservations) meets(held, mine navmesh.LaneLeg) bool {
	// Two npcs meet if one is leaving where the other comes in, or if they are
	// leaving by different ends
	meets := held.Leaves && mine.Enters && r.same(held.Out, mine.In)
	meets = meets || (held.Enters && mine.Leaves && r.same(mine.Out, held.In))
	return meets || (held.Leaves && mine.Leaves && !r.same(held.Out, mine.Out))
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

// same returns true if two ends of a lane are close enough to be the same.
func (r *laneReservations) same(a, b math.Vector) bool {
	return a.Sub(b).Len() <= r.tuning.PointTolerance
}

// ahead returns the closest npc that is on its way into the first lane of a crossing by the
// same end and has not gone in yet. The flag is false if there is none. Only the holders
// that the given function accepts count.
func (r *laneReservations) ahead(npc entity.Entity, position math.Vector, crossing navmesh.LaneCrossing, counts func(entity.Entity) bool) (entity.Entity, bool) {
	var closest entity.Entity
	closestDistance, found := float32(0), false

	leg := crossing.Legs[0]
	for other, holder := range r.holders[leg.Lane] { //nolint:simulation_determinism // picks the closest, and the lower id of two equally close
		if other == npc || holder.inside || !holder.leg.Enters || !leg.Enters || !r.same(holder.leg.In, leg.In) || !counts(other) {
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
	var closest entity.Entity
	closestDistance, found := float32(0), false

	for _, leg := range crossing.Legs {
		for other, holder := range r.holders[leg.Lane] { //nolint:simulation_determinism // picks the closest, and the lower id of two equally close
			if other == npc || !counts(other) {
				continue
			}

			if !r.meets(holder.leg, leg) {
				continue
			}

			if distance := holder.position.Sub(position).Len(); !found || distance < closestDistance || (distance == closestDistance && other.ID < closest.ID) {
				closest, closestDistance, found = other, distance, true
			}
		}
	}

	return closest, found
}

// negotiateLane claims the lane that the route goes through next, or has the npc wait short
// of it while others are coming through the other way.
func (u *npcUpdate) negotiateLane(route []int, waypoints []math.Vector) {
	crossing, ok := u.s.LaneMap().Next(route, u.s.legs)
	u.s.legs = crossing.Legs
	if !ok {
		return
	}

	u.s.lanePath = append(append(u.s.lanePath[:0], u.position), waypoints...)
	path := u.s.lanePath
	distance := float32(0)
	if !crossing.Inside {
		distance = math.DistanceAlongPath(path, crossing.Entry)
	}
	if distance > u.s.Tuning.Lanes.RequestDistance {
		return
	}

	// An npc that gives way waits for any npc coming the other way. One that
	// does not takes turns with the others that do not: it waits for one coming
	// the other way, and for one about to go in ahead of it.
	firm := !u.path.Behavior.traits().givesWay
	counts := u.s.holdsLane
	if firm {
		counts = u.s.holdsFirm
	}

	holder, opposed := u.s.lanes.opposing(u.entity, u.position, crossing, counts)
	if !opposed && firm && !crossing.Inside {
		holder, opposed = u.s.lanes.ahead(u.entity, u.position, crossing, counts)
	}
	wait := opposed && !crossing.Inside && !u.s.lanes.holds(u.entity, crossing.Legs[0].Lane)

	// One that is about to go in does not while another has waited long for the lane the
	// other way, so that a stream of npcs does not keep it out for ever
	starved := false
	if !wait && !crossing.Inside && !u.s.lanes.holds(u.entity, crossing.Legs[0].Lane) {
		if waiter, ok := u.s.lanes.starved(u.entity, crossing); ok && u.s.lanes.yield(u.entity, u.elapsedMs) {
			holder, wait, starved = waiter, true, true
		}
	}

	// An npc that waits where it stops the one it is waiting for would wait
	// forever. It goes on if that takes it away from the other npc, and
	// otherwise gets out of its way.
	if holderPosition, stopped := u.s.stoppedBy(holder, u.entity); wait && stopped && !u.steppingAside && len(waypoints) > 0 {
		if waypoints[0].Sub(u.position).Dot(holderPosition.Sub(u.position)) <= 0 {
			wait = false
		} else if u.path.stepAside.cooldownMs == 0 && u.s.canStepAside(u.entity, u.path) {
			u.beginStepAside([]entity.Entity{holder}, true)
		}
	}

	if wait {
		if !starved {
			u.s.lanes.wait(u.entity, u.position, crossing, u.elapsedMs)
		}

		u.waitingForLane, u.laneHolderID = true, holder.ID
		u.path.Waypoints = math.TruncatePath(path, max(0, distance-u.s.Tuning.Lanes.Standoff))
	} else {
		u.s.lanes.done(u.entity, crossing)
		u.s.lanes.claim(u.entity, u.position, crossing)
	}

	if crossing.Inside {
		retreat, ok := u.s.lanes.retreat(u.entity, crossing.Legs[0].Lane, u.position)
		if !ok {
			retreat = stdmath.MaxFloat32
		}
		u.path.laneRetreat = retreat
	}
}

// holdsLane returns true if an npc holds a lane and is getting somewhere. The claim of one
// that is stuck is not worth waiting for.
func (s *npcMovementSystem) holdsLane(npc entity.Entity) bool {
	component, ok := s.PathfindingComponentManager.GetComponent(npc)
	return !ok || !component.Stuck(&s.Tuning.Patience)
}

// holdsFirm returns true if an npc is one that does not give way at a lane and is getting
// somewhere. The claim of one that is stuck is not worth waiting for.
func (s *npcMovementSystem) holdsFirm(npc entity.Entity) bool {
	component, ok := s.PathfindingComponentManager.GetComponent(npc)
	return ok && !component.Behavior.traits().givesWay && !component.Stuck(&s.Tuning.Patience)
}
