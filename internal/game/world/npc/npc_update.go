package npc

import (
	"slices"

	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

// npcUpdate moves one npc through one update. The steps run in the order that Process calls
// them, and each leaves what it decided on the npc's pathfinding component or here for the
// steps after it.
type npcUpdate struct {
	s         *npcMovementSystem
	entity    entity.Entity
	body      *physics.Body
	path      *PathfindingComponent
	elapsedMs int64

	// position is where the npc was when the update began. Nothing moves it before the next
	// physics step, so this is where it is throughout.
	position math.Vector

	// goal is where the npc is walking to in this update, if anywhere: its destination, or
	// the spot it is stepping aside to. steppingAside is true if it is the latter. Both are
	// settled by chooseGoal and hold for the rest of the update, even if a later step decides
	// that the npc should step aside or stop doing so from the next update on.
	goal          *math.Vector
	steppingAside bool

	// waitingForLane is true if the npc is waiting for the npc laneHolderID to come out of
	// a lane.
	waitingForLane bool
	laneHolderID   int64
}

const (
	// The physics system damps velocity every step, so an npc settles at a cruising speed
	// of steeringGain/(steeringGain+2) of desiredSpeed (the 2 is the linear damping rate).
	desiredSpeed = float32(0.15)
	maxSpeed     = constants.WalkSpeed

	// steeringGain is how quickly velocity converges on the desired velocity. A low gain
	// makes the npc drift in its old direction for a long time after a waypoint changes.
	steeringGain = float32(8.0)
	maxForce     = float32(2.0)

	slowingRadius = float32(80.0)
	maxTurnRate   = float32(6.0)

	// Within cornerRadius of an intermediate waypoint the npc slows in proportion to how
	// sharply the path turns there, down to minCornerSpeedFactor for a right angle or more.
	// Momentum carries the npc past a corner, and a one-tile corridor has almost no slack.
	cornerRadius         = float32(48.0)
	minCornerSpeedFactor = float32(0.25)

	// arrivalRadius is how close an npc gets to where it is going before it has arrived.
	arrivalRadius = float32(30)

	// A body at rest within reach of an npc's target is standing on it, and
	// occupiedTargetMargin is how far short of touching that body the npc may come to
	// rest and have arrived.
	occupiedTargetMargin = float32(40.0)

	// An npc that avoidance has slowed to less than impededSpeedFactor of the speed it
	// wants to go at is stopped by the body in its way.
	impededSpeedFactor = float32(0.5)

	// cruiseFactor is the fraction of the velocity an npc is steered toward that it settles
	// at if nothing is in its way.
	cruiseFactor = steeringGain / (steeringGain + physics.LinearDamping)
)

// chooseDestination forgets the blocked spots that have cleared, picks the place near its
// target that the npc walks to, and keeps track of how long it has gone without getting
// anywhere.
func (u *npcUpdate) chooseDestination() {
	releaseSpots(u.path, u.s.crowd, u.entity, u.elapsedMs)

	// An npc with nowhere to go moves out of the way of one that it has stopped
	u.path.stepAside.cooldownMs = max(0, u.path.stepAside.cooldownMs-u.elapsedMs)

	// Several npcs sent to one target each walk to a place of their own near it
	u.path.destination.cooldownMs = max(0, u.path.destination.cooldownMs-u.elapsedMs)

	target := u.path.Target
	if target == nil {
		u.path.destination.position = nil
		u.path.StuckMs = 0
		return
	}

	retargeted := !u.path.destination.chosenFor(*target)
	occupied := !retargeted && u.path.destination.cooldownMs == 0 && u.s.destinationOccupied(u.entity, *u.path.destination.position)

	if retargeted || occupied {
		u.path.destination.choose(u.s.destination(u.entity, u.position, *target), *target)
	}

	// An npc that has not left the place where it last got somewhere is stuck
	u.path.track(u.position, retargeted, u.elapsedMs)
}

// chooseGoal decides where the npc walks to in this update: its destination, or a spot out
// of the way of another npc. The askers are the npcs that each npc has stopped.
func (u *npcUpdate) chooseGoal(askers map[entity.Entity]entity.Entity) {
	u.goal = u.path.destination.position
	if u.goal != nil {
		// One with somewhere to go only steps aside for an npc coming out of a lane
		if !u.path.stepAside.forLane {
			u.path.stepAside.position = nil
		}
		if u.path.stepAside.position != nil {
			u.goal = u.path.stepAside.position
		}
	} else {
		u.path.stepAside.forLane = false
		if asker, ok := askers[u.entity]; ok && u.path.stepAside.position == nil && u.path.stepAside.cooldownMs == 0 && u.s.canStepAside(u.entity, u.path) {
			u.beginStepAside(asker, false)
		}

		u.goal = u.path.stepAside.position
	}

	u.steppingAside = u.goal != nil && u.goal == u.path.stepAside.position
}

// entering returns which nodes of the navigation graph an npc may plan its way through,
// which is nil for one that may go anywhere. A doorway is in no room and is open to all
// unless its door is locked: one that leads only to a room the npc may not enter leads it
// nowhere. The room that the npc is standing in is open to it too, whatever room that is,
// so that it can walk out.
func (s *npcMovementSystem) entering(path *PathfindingComponent, position math.Vector) func(node int) bool {
	if path.CanEnter == nil {
		if !s.AnyDoorLocked() {
			return nil
		}

		return s.unlocked
	}

	// One that has been carried outside may go back in by the room it is nearest.
	here := s.Rooms.AtPoint(position)
	if here == rooms.Outside {
		if closest, ok := s.Mesh().ClosestPoint(position); ok {
			here = s.Rooms.AtPoint(closest)
		}
	}

	return func(node int) bool {
		if s.NodeLocked(node) {
			return false
		}

		room := s.NodeRoom(node)
		return room == rooms.Outside || room == here || path.CanEnter(room)
	}
}

// planRoute plans the way to the goal and leaves its waypoints on the pathfinding component.
// An npc with no goal, or with no way to it, is left with none.
func (u *npcUpdate) planRoute() {
	u.path.laneRetreat = -1

	if u.goal == nil {
		u.path.Waypoints = nil
		return
	}

	waypoints, route, ok := u.plan()
	if !ok {
		// The target is unreachable; give up rather than walking straight at it
		if !u.steppingAside {
			u.path.Target = nil
		}
		u.path.stepAside.position = nil
		u.path.Waypoints = nil
		return
	}

	u.path.Waypoints = waypoints
	u.negotiateLane(route, waypoints)

	// Two npcs that have stopped for each other get nowhere, and two that meet in
	// a lane cannot pass. One of them gets out of the way and lets the other by.
	if !u.steppingAside && u.path.Target != nil && u.path.stepAside.cooldownMs == 0 && u.s.yields(u.entity, u.path) {
		u.beginStepAside(u.path.BlockedBy, true)
	}
}

// plan returns the way from where the npc is to its goal: the waypoints, and the nodes of
// the navigation graph they pass through. The flag is false if there is no way.
//
// An npc that stands where it stood, with the goal it had, in a world whose mesh and locks
// are as they were, is given the way that was planned for it last: a plan is worked out
// from those and from nothing else, so planning again would give the same. That is most
// of the plans of an npc that is waiting for another, which are the costly ones.
func (u *npcUpdate) plan() (waypoints []math.Vector, route []int, _ bool) {
	planned := &u.path.planned
	avoiding := len(u.path.blockedSpots) > 0
	navigation, locks := u.s.Navigation(), u.s.Locks()

	// The way that is held is good for as long as what it was searched for with is what
	// it would be searched for with now. What CanEnter answers cannot be compared with
	// what it answered before, so the nodes of the way of an npc that has one are asked
	// of it again, every time: it never walks on into a room that has just been shut to
	// it. That there was no way is not held for such an npc, since nothing says that a
	// room has not been opened to it.
	held := planned.to(*u.goal, u.path.obstructions, avoiding, navigation, locks)
	if held && u.path.CanEnter != nil && !planned.found {
		held = false
	}

	if held && planned.position == u.position && u.mayEnter(planned.route) {
		return planned.waypoints, planned.route, planned.found
	}

	// One that has moved, toward the same goal in the same world, is nearly always still
	// among the nodes it planned its way through. It keeps them, and only the way through
	// what is left of them is worked out again, from where it now is.
	if held && planned.found {
		if waypoints, route, ok := u.follow(); ok {
			return waypoints, route, true
		}
	}

	// Stay away from the places where the npc found its way blocked. If that leaves no
	// way to the target, take the shortest way and wait at whatever blocks it.
	enter := u.s.entering(u.path, u.position)
	fallback := false
	waypoints, route, ok := u.s.Mesh().PlanWhere(u.position, *u.goal, u.path.obstructions, enter)
	if !ok && avoiding {
		waypoints, route, ok = u.s.Mesh().PlanWhere(u.position, *u.goal, nil, enter)
		fallback = ok
	}

	_, end, _ := u.s.Mesh().End(*u.goal)

	*planned = plannedRoute{
		end:          end,
		fallback:     fallback,
		held:         true,
		position:     u.position,
		goal:         *u.goal,
		obstructions: append(planned.obstructions[:0], u.path.obstructions...),
		avoiding:     avoiding,
		navigation:   navigation,
		locks:        locks,
		waypoints:    waypoints,
		route:        route,
		found:        ok,
	}

	return waypoints, route, ok
}

// mayEnter returns true if the npc may still pass through every one of the given nodes. One
// that may go anywhere is not asked: a door locked on its way is a change to the locks of
// the world, which the way that is held is compared with.
func (u *npcUpdate) mayEnter(route []int) bool {
	if u.path.CanEnter == nil {
		return true
	}

	enter := u.s.entering(u.path, u.position)
	for _, node := range route {
		if !enter(node) {
			return false
		}
	}

	return true
}

const (
	// routeRefreshMs is how long an npc follows the nodes it planned its way through
	// before it searches for them again. Nothing tells it that a shorter way has opened
	// that does not change the mesh or a lock, and this is how soon it finds out.
	routeRefreshMs = int64(500)

	// fallbackRefreshMs is how long it follows a way that is not clear of its blocked
	// spots, having found none that is. Whether one is clear depends on where it stands,
	// so it looks again sooner.
	fallbackRefreshMs = int64(100)
)

// follow returns the way from where the npc is through what is left of the nodes it last
// planned its way through, to where that way ended. The flag is false if it is no longer in
// any of them, having been pushed or carried out of them, or if it has followed them for
// long enough that they are to be searched for again.
func (u *npcUpdate) follow() (waypoints []math.Vector, route []int, _ bool) {
	planned := &u.path.planned

	limitMs := routeRefreshMs
	if planned.fallback {
		limitMs = fallbackRefreshMs
	}

	planned.ageMs += u.elapsedMs
	if planned.ageMs >= limitMs {
		return nil, nil, false
	}

	node, ok := u.s.Mesh().Locate(u.position)
	if !ok {
		return nil, nil, false
	}

	at := slices.Index(planned.route, node)
	if at < 0 {
		return nil, nil, false
	}

	// The nodes behind the npc are let go before the rest are asked about: one that was
	// let out of a room it may not enter has no way back into it.
	if !u.mayEnter(planned.route[at:]) {
		return nil, nil, false
	}

	planned.position = u.position
	planned.route = planned.route[at:]
	// The waypoints are written over the ones the npc had, which nothing else holds: what
	// reads them from the component reads them again on every update or copies them.
	planned.waypoints = u.s.Mesh().FollowInto(planned.waypoints, planned.route, u.position, planned.end)

	return planned.waypoints, planned.route, true
}

// approachVelocity returns the velocity that takes the npc toward a waypoint with nothing in
// its way. It slows down on the way in to the last waypoint, and for a corner at any other.
func (u *npcUpdate) approachVelocity(waypoint math.Vector) math.Vector {
	toWaypoint := waypoint.Sub(u.position)
	speed := desiredSpeed

	if len(u.path.Waypoints) == 1 {
		// Slow down on the way in to the target
		if distance := toWaypoint.Len(); distance < slowingRadius {
			speed *= distance / slowingRadius
		}
	} else if distance := toWaypoint.Len(); distance < cornerRadius {
		afterCorner := u.path.Waypoints[1].Sub(waypoint)
		alignment := toWaypoint.Normalize().Dot(afterCorner.Normalize())
		cornerFactor := max(minCornerSpeedFactor, alignment)
		speed *= cornerFactor + (1-cornerFactor)*(distance/cornerRadius)
	}

	return toWaypoint.Normalize().Muls(speed)
}

// avoidBodies adjusts the velocity the npc would like to move at so that it keeps clear of
// the bodies around it, if it is one that does. It returns the adjusted velocity and the
// body that has stopped the npc, with a flag that is false if none has.
func (u *npcUpdate) avoidBodies(preferred math.Vector) (_ math.Vector, by avoidanceNeighbor, blocked bool) {
	// The velocity that the npc settles at if nothing is in its way
	cruise := preferred.Muls(cruiseFactor)

	// Every velocity weighed below is one the npc would settle at, and none is faster
	// than this one
	reach := u.s.withinReach(u.entity, u.position, cruise.Len())

	// What is asked of each neighbor below, for each velocity, is worked out of it once
	u.s.approaches = approachesTo(u.s.approaches[:0], u.position, reach)
	approaches := u.s.approaches

	if u.path.Behavior.traits().avoids {
		nearby := u.s.Mesh().Within(u.position, avoidanceLookahead, u.s.nearby[:0])
		u.s.nearby = nearby

		walkable := func(point math.Vector) bool {
			return navmesh.OnMesh(nearby, point)
		}

		avoiding := avoid(
			u.position, u.body.LinearVelocity, preferred,
			approaches, walkable,
			u.path.Behavior.traits().sidesteps,
			desiredSpeed, cruiseFactor,
		)

		if avoiding.Len() < impededSpeedFactor*preferred.Len() {
			if _, i := firstApproach(approaches, cruise); i >= 0 {
				by, blocked = reach[i], true
			}
		}
		preferred = avoiding
	}

	// An npc that is making less than half its speed with a body right in front of it is
	// stopped by that body, whether it is pushing against the body or being pushed back
	if !blocked && u.body.LinearVelocity.Len() < impededSpeedFactor*cruise.Len() {
		if t, i := firstApproach(approaches, cruise); t <= avoidanceMinTimeMs && i >= 0 {
			by, blocked = reach[i], true
		}
	}

	return preferred, by, blocked
}

const (
	// A shove npc that a body has stopped for shoveLeanDelayMs turns shoveLeanAngle to its
	// right, where the mesh extends that way.
	shoveLeanDelayMs = int64(250)
	shoveLeanAngle   = float32(stdmath.Pi / 3)
)

// lean turns the velocity of an npc that walks into bodies to its right once one has stopped
// it, so that two of them pushing against each other slide past instead of staying nose to
// nose. It only turns the npc where the navigation mesh extends that way.
func (u *npcUpdate) lean(preferred math.Vector, blocked bool) math.Vector {
	if !u.path.Behavior.traits().leans || !blocked || u.path.BlockedMs < shoveLeanDelayMs {
		return preferred
	}

	lean := preferred.Rotate(shoveLeanAngle)

	u.s.nearby = u.s.Mesh().Within(u.position, avoidanceLookahead, u.s.nearby[:0])
	if navmesh.OnMesh(u.s.nearby, u.position.Add(lean.Normalize().Muls(avoidanceLookahead))) {
		return lean
	}

	return preferred
}

// laneBlocker returns the body that has stopped the npc, given the one that has stopped it
// bodily, if any has. An npc waiting for a lane with nothing else in its way is stopped by
// the npc that is coming through it, wherever that npc is, if it is one that can be run
// into.
func (u *npcUpdate) laneBlocker(by avoidanceNeighbor, blocked bool) (avoidanceNeighbor, bool) {
	if blocked || !u.waitingForLane {
		return by, blocked
	}

	if holder, ok := u.s.crowd.find(u.laneHolderID); ok && holder.Entity != u.entity {
		return holder, true
	}

	return by, false
}

// updateBlocked keeps track of how long the npc has been stopped by the given body, if it
// has been stopped, and acts on its patience running out.
func (u *npcUpdate) updateBlocked(by avoidanceNeighbor, blocked bool) {
	if !blocked {
		u.path.BlockedMs = 0
		return
	}

	previousMs := u.path.stoppedBy(by.Entity, u.elapsedMs)

	// Each time its patience runs out, an npc that reroutes gives up on getting past
	// a body that is not going anywhere. A body that is moving is left to avoidance.
	patience := u.path.patience()
	outOfPatience := u.path.BlockedMs/patience > previousMs/patience

	if !u.steppingAside && u.path.BlockedMs >= settlePatience*patience && u.s.standing(by) && by.Position.Sub(*u.goal).Len() < settleRadius {
		// A body with nowhere to go is in the way this close to where the npc was
		// going, so this is as close as it gets
		u.path.Target = nil
	}

	if u.steppingAside {
		// An npc stepping aside that cannot get to where it was going stays put
		if outOfPatience {
			u.path.stepAside.position = nil
		}
	} else if u.path.Behavior.traits().reroutes && outOfPatience && by.Velocity.Len() < constants.RestingSpeed && !u.s.waitsFor(u.entity, by.Entity) {
		blockSpot(u.path, by.Position)
	}
}

// steer accelerates the npc toward the velocity it would like to move at.
func (u *npcUpdate) steer(preferred math.Vector) {
	match := VelocityMatch{Velocity: &u.body.LinearVelocity, Desired: preferred}
	force := match.Calculate().Muls(steeringGain).ClampLen(maxForce)

	dt := float32(u.elapsedMs) / 1000.0
	u.body.LinearVelocity = u.body.LinearVelocity.Add(force.Muls(dt))

	u.body.LinearVelocity = u.body.LinearVelocity.ClampLen(maxSpeed)
}

// turn turns the npc toward the direction it is moving in, no faster than maxTurnRate.
func (u *npcUpdate) turn() {
	v := u.body.LinearVelocity
	if v.Len() <= 0.0001 {
		return
	}

	targetAngle := walking.Facing(v)

	dt := float32(u.elapsedMs) / 1000.0
	maxDelta := maxTurnRate * dt
	current := u.body.Orient
	delta := math.Clamp(math.ShortestAngleDiff(current, targetAngle), -maxDelta, maxDelta)

	if newAngle := math.NormalizeAngle(current + delta); u.body.Orient != newAngle {
		u.body.SetOrient(newAngle)
	}
}

// checkArrival ends the npc's walk once it has reached the last waypoint of its path.
func (u *npcUpdate) checkArrival(waypoint math.Vector) {
	if len(u.path.Waypoints) != 1 || u.waitingForLane {
		return
	}

	radius := arrivalRadius
	if u.steppingAside {
		radius = stepAsideArrivalRadius
	}
	arrived := waypoint.Sub(u.body.Position).Len() < radius

	// An npc that keeps clear of other bodies cannot reach a target that one of them
	// is standing on. It has arrived once it has stopped for that body.
	if u.path.Behavior.traits().avoids && u.body.LinearVelocity.Len() < constants.RestingSpeed {
		for _, neighbor := range u.s.crowd.around(u.entity, waypoint, avoidanceRadius) {
			occupied := neighbor.Position.Sub(waypoint).Len() < avoidanceRadius && neighbor.Velocity.Len() < constants.RestingSpeed
			if occupied && neighbor.Position.Sub(u.body.Position).Len() < avoidanceRadius+occupiedTargetMargin {
				arrived = true
			}
		}
	}

	if arrived {
		if !u.steppingAside {
			u.path.Target = nil
		}
		u.path.stepAside.position = nil
	}
}

const (
	// An npc settles for where it is once a body with nowhere to go, within settleRadius of
	// where the npc is going, has stopped it for settlePatience times its patience.
	settleRadius   = 2 * destinationSpacing
	settlePatience = 2
)
