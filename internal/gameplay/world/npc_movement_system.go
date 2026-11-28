package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

type npcMovementSystem struct {
	*World
	lanes laneReservations

	// nearby is scratch space for the triangles of the navigation mesh within reach of the
	// npc being moved, kept from one npc to the next to save allocating it.
	nearby []maps.Bound
}

func NewNpcMovementSystem(ctx *World) system.System {
	return &npcMovementSystem{World: ctx}
}

func (s *npcMovementSystem) Init() {}
func (s *npcMovementSystem) Exit() {}

const (
	// The physics system damps velocity every step, so an npc settles at a cruising speed
	// of steeringGain/(steeringGain+2) of desiredSpeed (the 2 is the linear damping rate).
	desiredSpeed = float32(0.15)
	maxSpeed     = float32(0.35)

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

func (s *npcMovementSystem) Process(elapsedMs int64) {
	askers := s.askers()
	s.lanes.advance(s.Base)

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		u := &npcUpdate{
			s:         s,
			entity:    entity,
			body:      physicsComponent.Body,
			path:      pathfindingComponent,
			neighbors: s.neighbors(entity),
			position:  physicsComponent.Body.Position,
			elapsedMs: elapsedMs,
		}

		u.chooseDestination()
		u.chooseGoal(askers)
		u.planRoute()

		if len(u.path.Waypoints) == 0 {
			u.body.LinearVelocity = math.Vector{0, 0}
			u.path.BlockedMs = 0
			continue
		}

		// The waypoint is where the npc is headed for the whole of the update, whatever
		// becomes of its path along the way
		waypoint := u.path.Waypoints[0]

		preferred, blocker := u.avoidBodies(u.approachVelocity(waypoint))
		preferred = u.lean(preferred, blocker)
		blocker = u.laneBlocker(blocker)

		u.updateBlocked(blocker)
		u.steer(preferred)
		u.turn()
		u.checkArrival(waypoint)
	}
}

// npcUpdate moves one npc through one update. The steps run in the order that Process calls
// them, and each leaves what it decided on the npc's pathfinding component or here for the
// steps after it.
type npcUpdate struct {
	s         *npcMovementSystem
	entity    entity.Entity
	body      *physics.Body
	path      *PathfindingComponent
	neighbors []avoidanceNeighbor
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

// chooseDestination forgets the blocked spots that have cleared, picks the place near its
// target that the npc walks to, and keeps track of how long it has gone without getting
// anywhere.
func (u *npcUpdate) chooseDestination() {
	releaseSpots(u.path, u.neighbors, u.elapsedMs)

	// An npc with nowhere to go moves out of the way of one that it has stopped
	u.path.stepAsideCooldownMs = max(0, u.path.stepAsideCooldownMs-u.elapsedMs)

	// Several npcs sent to one target each walk to a place of their own near it
	u.path.destinationCooldownMs = max(0, u.path.destinationCooldownMs-u.elapsedMs)

	target := u.path.Target
	if target == nil {
		u.path.destination = nil
		u.path.StuckMs = 0
		return
	}

	retargeted := u.path.destination == nil || u.path.destinationTarget != *target
	occupied := !retargeted && u.path.destinationCooldownMs == 0 && u.s.destinationOccupied(*u.path.destination, u.neighbors)

	if retargeted || occupied {
		destination := u.s.destination(u.entity, u.position, *target, u.neighbors)
		u.path.destination = &destination
		u.path.destinationTarget = *target
		u.path.destinationCooldownMs = destinationCooldownMs
	}

	// An npc that has not left the place where it last got somewhere is stuck
	if retargeted || u.position.Sub(u.path.stuckAnchor).Len() > stuckRadius {
		u.path.stuckAnchor = u.position
		u.path.StuckMs = 0
	} else {
		u.path.StuckMs += u.elapsedMs
	}
}

// chooseGoal decides where the npc walks to in this update: its destination, or a spot out
// of the way of another npc. The askers are the npcs that each npc has stopped.
func (u *npcUpdate) chooseGoal(askers map[entity.Entity]entity.Entity) {
	u.goal = u.path.destination
	if u.goal != nil {
		// One with somewhere to go only steps aside for an npc coming out of a lane
		if !u.path.stepAsideForLane {
			u.path.stepAside = nil
		}
		if u.path.stepAside != nil {
			u.goal = u.path.stepAside
		}
	} else {
		u.path.stepAsideForLane = false
		if asker, ok := askers[u.entity]; ok && u.path.stepAside == nil && u.path.stepAsideCooldownMs == 0 && u.s.canStepAside(u.entity, u.path) {
			u.beginStepAside(asker, false)
		}

		u.goal = u.path.stepAside
	}

	u.steppingAside = u.goal != nil && u.goal == u.path.stepAside
}

// beginStepAside looks for a spot out of the way of another npc for this one to walk to
// from the next update on. Whether or not there is one, the npc does not look again until
// its cooldown has run out.
func (u *npcUpdate) beginStepAside(asker entity.Entity, forLane bool) {
	if point, ok := u.s.stepAsidePoint(u.position, asker, u.neighbors); ok {
		u.path.stepAside = &point
		if forLane {
			u.path.stepAsideForLane = true
		}
	}

	u.path.stepAsideCooldownMs = stepAsideCooldownMs
}

// planRoute plans the way to the goal and leaves its waypoints on the pathfinding component.
// An npc with no goal, or with no way to it, is left with none.
func (u *npcUpdate) planRoute() {
	u.path.laneRetreat = -1

	if u.goal == nil {
		u.path.Waypoints = nil
		return
	}

	// Stay away from the places where the npc found its way blocked. If that leaves no
	// way to the target, take the shortest way and wait at whatever blocks it.
	waypoints, route, ok := u.s.plan(u.position, *u.goal, u.path.blockedSpots)
	if !ok && len(u.path.blockedSpots) > 0 {
		waypoints, route, ok = u.s.plan(u.position, *u.goal, nil)
	}

	if !ok {
		// The target is unreachable; give up rather than walking straight at it
		if !u.steppingAside {
			u.path.Target = nil
		}
		u.path.stepAside = nil
		u.path.Waypoints = nil
		return
	}

	u.path.Waypoints = waypoints
	u.negotiateLane(route, waypoints)

	// Two npcs that have stopped for each other get nowhere, and two that meet in
	// a lane cannot pass. One of them gets out of the way and lets the other by.
	if !u.steppingAside && u.path.Target != nil && u.path.stepAsideCooldownMs == 0 && u.s.yields(u.entity, u.path) {
		u.beginStepAside(u.path.BlockedBy, true)
	}
}

// negotiateLane claims the lane that the route goes through next, or has the npc wait short
// of it while others are coming through the other way.
func (u *npcUpdate) negotiateLane(route []int, waypoints []math.Vector) {
	crossing, ok := u.s.lanes.lanes.next(route)
	if !ok {
		return
	}

	path := append([]math.Vector{u.position}, waypoints...)
	distance := float32(0)
	if !crossing.inside {
		distance = distanceAlong(path, crossing.entry)
	}
	if distance > laneRequestDistance {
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
	if !opposed && firm && !crossing.inside {
		holder, opposed = u.s.lanes.ahead(u.entity, u.position, crossing, counts)
	}
	wait := opposed && !crossing.inside && !u.s.lanes.holds(u.entity, crossing.legs[0].lane)

	// An npc that waits where it stops the one it is waiting for would wait
	// forever. It goes on if that takes it away from the other npc, and
	// otherwise gets out of its way.
	if holderPosition, stopped := u.s.stoppedBy(holder, u.entity); wait && stopped && !u.steppingAside && len(waypoints) > 0 {
		if waypoints[0].Sub(u.position).Dot(holderPosition.Sub(u.position)) <= 0 {
			wait = false
		} else if u.path.stepAsideCooldownMs == 0 && u.s.canStepAside(u.entity, u.path) {
			u.beginStepAside(holder, true)
		}
	}

	if wait {
		u.waitingForLane, u.laneHolderID = true, holder.ID
		u.path.Waypoints = truncatePath(path, math.Max(0, distance-laneStandoff))
	} else {
		u.s.lanes.claim(u.entity, u.position, crossing)
	}

	if crossing.inside {
		retreat, ok := u.s.lanes.retreat(u.entity, crossing.legs[0].lane, u.position)
		if !ok {
			retreat = stdmath.MaxFloat32
		}
		u.path.laneRetreat = retreat
	}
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
		cornerFactor := math.Max(minCornerSpeedFactor, alignment)
		speed *= cornerFactor + (1-cornerFactor)*(distance/cornerRadius)
	}

	return toWaypoint.Normalize().Muls(speed)
}

// avoidBodies adjusts the velocity the npc would like to move at so that it keeps clear of
// the bodies around it, if it is one that does. It returns the adjusted velocity and the
// index of the neighbor that has stopped the npc, or -1 if none has.
func (u *npcUpdate) avoidBodies(preferred math.Vector) (_ math.Vector, blocker int) {
	// The velocity that the npc settles at if nothing is in its way
	cruise := preferred.Muls(cruiseFactor)

	blocker = -1

	if u.path.Behavior.traits().avoids {
		nearby := u.s.nearbyTriangles(u.position, u.s.nearby[:0])
		u.s.nearby = nearby

		walkable := func(point math.Vector) bool {
			return onMesh(nearby, point)
		}

		avoiding := avoid(
			u.position, u.body.LinearVelocity, preferred,
			u.neighbors, walkable,
			u.path.Behavior.traits().sidesteps,
			desiredSpeed, cruiseFactor,
		)

		if avoiding.Len() < impededSpeedFactor*preferred.Len() {
			_, blocker = firstCollision(u.position, cruise, u.neighbors)
		}
		preferred = avoiding
	}

	// An npc that is making less than half its speed with a body right in front of it is
	// stopped by that body, whether it is pushing against the body or being pushed back
	if blocker < 0 && u.body.LinearVelocity.Len() < impededSpeedFactor*cruise.Len() {
		if t, i := firstCollision(u.position, cruise, u.neighbors); t <= avoidanceMinTimeMs {
			blocker = i
		}
	}

	return preferred, blocker
}

// lean turns the velocity of an npc that walks into bodies to its right once one has stopped
// it, so that two of them pushing against each other slide past instead of staying nose to
// nose. It only turns the npc where the navigation mesh extends that way.
func (u *npcUpdate) lean(preferred math.Vector, blocker int) math.Vector {
	if !u.path.Behavior.traits().leans || blocker < 0 || u.path.BlockedMs < shoveLeanDelayMs {
		return preferred
	}

	sin, cos := math.Sin32(shoveLeanAngle), math.Cos32(shoveLeanAngle)
	lean := math.Vector{X: preferred.X*cos - preferred.Y*sin, Y: preferred.X*sin + preferred.Y*cos}

	u.s.nearby = u.s.nearbyTriangles(u.position, u.s.nearby[:0])
	if onMesh(u.s.nearby, u.position.Add(lean.Normalize().Muls(avoidanceLookahead))) {
		return lean
	}

	return preferred
}

// laneBlocker returns the index of the neighbor that has stopped the npc, given the one that
// has stopped it bodily. An npc waiting for a lane with nothing else in its way is stopped
// by the npc that is coming through it.
func (u *npcUpdate) laneBlocker(blocker int) int {
	if blocker >= 0 || !u.waitingForLane {
		return blocker
	}

	for i, neighbor := range u.neighbors {
		if neighbor.Entity.ID == u.laneHolderID {
			blocker = i
		}
	}

	return blocker
}

// updateBlocked keeps track of how long the npc has been stopped by the neighbor at the given
// index, and acts on its patience running out.
func (u *npcUpdate) updateBlocked(blocker int) {
	if blocker < 0 {
		u.path.BlockedMs = 0
		return
	}

	by := u.neighbors[blocker]
	if u.path.BlockedBy != by.Entity {
		u.path.BlockedMs = 0
	}

	previousMs := u.path.BlockedMs
	u.path.BlockedMs += u.elapsedMs
	u.path.BlockedBy = by.Entity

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
			u.path.stepAside = nil
		}
	} else if u.path.Behavior.traits().reroutes && outOfPatience && by.Velocity.Len() < restingSpeed && !u.s.waitsFor(u.entity, by.Entity) {
		blockSpot(u.path, by.Position)
	}
}

// steer accelerates the npc toward the velocity it would like to move at.
func (u *npcUpdate) steer(preferred math.Vector) {
	manager := NewSteeringManager(maxForce)
	manager.AddBehavior(&VelocityMatch{
		Velocity: &u.body.LinearVelocity,
		Desired:  preferred,
	}, steeringGain)

	dt := float32(u.elapsedMs) / 1000.0
	u.body.LinearVelocity = u.body.LinearVelocity.Add(manager.Calculate().Muls(dt))

	if speed := u.body.LinearVelocity.Len(); speed > maxSpeed {
		u.body.LinearVelocity = u.body.LinearVelocity.Normalize().Muls(maxSpeed)
	}
}

// turn turns the npc toward the direction it is moving in, no faster than maxTurnRate.
func (u *npcUpdate) turn() {
	v := u.body.LinearVelocity
	if v.Len() <= 0.0001 {
		return
	}

	targetAngle := math.Atan232(v.Y, v.X)
	if targetAngle < 0 {
		targetAngle = (2 * stdmath.Pi) - (-targetAngle)
	}
	targetAngle += float32(stdmath.Pi / 2) // sprites face up at zero rotation

	dt := float32(u.elapsedMs) / 1000.0
	maxDelta := maxTurnRate * dt
	current := u.body.Orient
	delta := shortestAngleDiff(current, targetAngle)
	if delta > maxDelta {
		delta = maxDelta
	} else if delta < -maxDelta {
		delta = -maxDelta
	}

	if newAngle := normalizeAngle(current + delta); u.body.Orient != newAngle {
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
	if u.path.Behavior.traits().avoids && u.body.LinearVelocity.Len() < restingSpeed {
		for _, neighbor := range u.neighbors {
			occupied := neighbor.Position.Sub(waypoint).Len() < avoidanceRadius && neighbor.Velocity.Len() < restingSpeed
			if occupied && neighbor.Position.Sub(u.body.Position).Len() < avoidanceRadius+occupiedTargetMargin {
				arrived = true
			}
		}
	}

	if arrived {
		if !u.steppingAside {
			u.path.Target = nil
		}
		u.path.stepAside = nil
	}
}

const (
	// An npc settles for where it is once a body with nowhere to go, within settleRadius of
	// where the npc is going, has stopped it for settlePatience times its patience.
	settleRadius   = 2 * destinationSpacing
	settlePatience = 2
)

const (
	// A shove npc that a body has stopped for shoveLeanDelayMs turns shoveLeanAngle to its
	// right, where the mesh extends that way.
	shoveLeanDelayMs = int64(250)
	shoveLeanAngle   = float32(stdmath.Pi / 3)
)

// stuckRadius is how far an npc has to get from where it was for that to count as getting
// somewhere.
const stuckRadius = float32(32)

// restingSpeed is the speed below which a body has come to rest.
const restingSpeed = float32(0.02)

// walkableTolerance is how far outside the navigation mesh a point may be and still count as
// on it.
const walkableTolerance = float32(0.5)

// plan returns the waypoints of the shortest path from a position to a target that stays
// clear of the blocked spots, along with the nodes of the navigation graph that it passes
// through. The path ends at the point of the navigation mesh closest to the target. The flag
// is false if there is no such path.
func (s *npcMovementSystem) plan(position, target math.Vector, blocked []blockedSpot) (waypoints []math.Vector, route []int, _ bool) {
	var from, to maps.Bound
	minFromDist, minToDist := float32(stdmath.MaxFloat32), float32(stdmath.MaxFloat32)

	for _, room := range s.Base.Rooms {
		for _, bound := range room.Bounds {
			// Ensure the bound is a triangle
			if len(bound.Vertices) != 3 {
				continue
			}

			if fromDist := pointToTriangleDistance(position, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]); fromDist < minFromDist {
				minFromDist = fromDist
				from = bound
			}
			if toDist := pointToTriangleDistance(target, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]); toDist < minToDist {
				minToDist = toDist
				to = bound
			}
		}
	}
	if len(from.Vertices) != 3 || len(to.Vertices) != 3 {
		return nil, nil, false
	}

	// While standing in a doorway the npc is between two rooms. Start from the door itself
	// so that the path continues out the far side instead of turning back to approach it.
	for _, node := range s.Base.NavigationGraph.Nodes {
		if node.Door && pointInAxisAlignedBound(position, node.Bound.Vertices) {
			from = node.Bound
			break
		}
	}

	// The target may be inside a wall's margin or outside of the base entirely. End the
	// path at the closest point the npc can actually stand on.
	destination := closestPointOnTriangle(target, to.Vertices[0], to.Vertices[1], to.Vertices[2])

	route = search(s.Base.NavigationGraph, from.ID, to.ID, position, destination, blocked)
	if route == nil {
		return nil, nil, false
	}

	return smoothPath(s.Base.NavigationGraph, route, position, destination)[1:], route, true
}

// nearbyTriangles appends the triangles of the navigation mesh within avoidanceLookahead of
// a position to the given slice.
func (s *npcMovementSystem) nearbyTriangles(position math.Vector, nearby []maps.Bound) []maps.Bound {
	for _, room := range s.Base.Rooms {
		for _, bound := range room.Bounds {
			if len(bound.Vertices) == 3 && pointToTriangleDistance(position, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= avoidanceLookahead {
				nearby = append(nearby, bound)
			}
		}
	}

	return nearby
}

// stoppedBy returns the position of an npc, and whether it has been stopped by the given body.
func (s *npcMovementSystem) stoppedBy(npc, body entity.Entity) (math.Vector, bool) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(npc)
	if !ok {
		return math.Vector{}, false
	}
	pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(npc)
	if !ok {
		return math.Vector{}, false
	}

	return physicsComponent.Body.Position, pathfindingComponent.BlockedMs > 0 && pathfindingComponent.BlockedBy == body
}

// holdsLane accepts every npc that holds a lane.
func (s *npcMovementSystem) holdsLane(entity.Entity) bool {
	return true
}

// holdsFirm returns true if an npc is one that does not give way at a lane and is getting
// somewhere. The claim of one that is stuck is not worth waiting for.
func (s *npcMovementSystem) holdsFirm(npc entity.Entity) bool {
	component, ok := s.PathfindingComponentManager.GetComponent(npc)
	return ok && !component.Behavior.traits().givesWay && !component.Stuck()
}

// yields returns true if an npc should get out of the way of the npc that has stopped it. It
// does so if that npc is trying to get past it and will not or cannot get out of the way
// itself: one that does not step aside, or that is already getting out of the way of a third
// npc, or that is in a lane while this one is not. Of two in a lane, the one that backs out
// is the one with less far to go to get out of it. Of two in the open, where they can usually
// get around each other, the one created last gives up first.
func (s *npcMovementSystem) yields(npc entity.Entity, component *PathfindingComponent) bool {
	if component.BlockedMs < backOutDelayMs || !s.canStepAside(npc, component) {
		return false
	}

	other, ok := s.PathfindingComponentManager.GetComponent(component.BlockedBy)
	if !ok {
		return false
	}
	if _, stopped := s.stoppedBy(component.BlockedBy, npc); !stopped {
		return false
	}

	if !other.Behavior.traits().stepsAside || (other.stepAsideForLane && other.stepAside != nil) {
		return true
	}

	mine, theirs := component.laneRetreat, other.laneRetreat
	switch {
	case mine >= 0 && theirs >= 0:
		return mine < theirs || (mine == theirs && npc.ID > component.BlockedBy.ID)
	case mine >= 0:
		return false
	case theirs >= 0:
		return true
	default:
		return component.BlockedMs >= standoffDelayMs && npc.ID > component.BlockedBy.ID
	}
}

// canStepAside returns true if an npc is able and willing to move out of another's way.
func (s *npcMovementSystem) canStepAside(npc entity.Entity, component *PathfindingComponent) bool {
	if healthComponent, ok := s.HealthComponentManager.GetComponent(npc); ok && healthComponent.Health <= 0 {
		return false
	}

	return component.Behavior.traits().stepsAside
}

const (
	// blockedSpotRadius is how far a body may be from a blocked spot and still be the one
	// standing at it.
	blockedSpotRadius = float32(32)

	// blockedSpotGraceMs is how long an npc goes on avoiding a blocked spot once there is no
	// longer a body at it. Without this an npc on its way around would turn back the moment
	// the body shifted, and then find it still in the way.
	blockedSpotGraceMs = int64(2000)
)

// blockSpot makes an npc avoid the place where a body is standing. An npc that is already
// avoiding that place has found its way around blocked as well, and gives it a wider berth.
func blockSpot(component *PathfindingComponent, body math.Vector) {
	for i, spot := range component.blockedSpots {
		if spot.position.Sub(body).Len() <= blockedSpotRadius {
			component.blockedSpots[i] = blockedSpot{
				position:    body,
				reach:       math.Min(spot.reach+blockedSpotReachStep, maxBlockedSpotReach),
				remainingMs: blockedSpotGraceMs,
			}
			return
		}
	}

	component.blockedSpots = append(component.blockedSpots, blockedSpot{
		position:    body,
		reach:       blockedSpotReach,
		remainingMs: blockedSpotGraceMs,
	})
}

// releaseSpots stops an npc avoiding the spots that have had no body at them for a while.
func releaseSpots(component *PathfindingComponent, neighbors []avoidanceNeighbor, elapsedMs int64) {
	spots := component.blockedSpots[:0]
	for _, spot := range component.blockedSpots {
		for _, neighbor := range neighbors {
			if neighbor.Position.Sub(spot.position).Len() <= blockedSpotRadius {
				spot.remainingMs = blockedSpotGraceMs + elapsedMs
			}
		}

		if spot.remainingMs -= elapsedMs; spot.remainingMs > 0 {
			spots = append(spots, spot)
		}
	}

	component.blockedSpots = spots
}

// waitsFor returns true if an npc should wait for the body in its way instead of looking for
// another way around it. Two npcs that have stopped for one another would otherwise both turn
// back, so the one created first waits for the other to do so.
func (s *npcMovementSystem) waitsFor(npc, blocker entity.Entity) bool {
	other, ok := s.PathfindingComponentManager.GetComponent(blocker)
	if !ok {
		return false
	}

	return other.Behavior.traits().reroutes && other.BlockedMs > 0 && other.BlockedBy == npc && npc.ID < blocker.ID
}

// neighbors returns the bodies that the given npc should keep clear of.
func (s *npcMovementSystem) neighbors(npc entity.Entity) []avoidanceNeighbor {
	var neighbors []avoidanceNeighbor
	for _, other := range s.ScientistCollection.Entities() {
		if other == npc {
			continue
		}

		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(other); ok && !physicsComponent.CollisionsDisabled {
			neighbors = append(neighbors, avoidanceNeighbor{
				Entity:   other,
				Position: physicsComponent.Body.Position,
				Velocity: physicsComponent.Body.LinearVelocity,
			})
		}
	}

	return neighbors
}

func pointInAxisAlignedBound(point math.Vector, vertices []math.Vector) bool {
	minX, minY := vertices[0].X, vertices[0].Y
	maxX, maxY := minX, minY
	for _, v := range vertices {
		minX, minY = math.Min(minX, v.X), math.Min(minY, v.Y)
		maxX, maxY = math.Max(maxX, v.X), math.Max(maxY, v.Y)
	}

	return minX <= point.X && point.X <= maxX && minY <= point.Y && point.Y <= maxY
}

func pointToTriangleDistance(point, a, b, c math.Vector) float32 {
	if maps.PointInTriangle(a, b, c, point) {
		return 0
	}

	// Calculate distances to each edge
	edgeDist1 := pointToSegmentDistance(point, a, b)
	edgeDist2 := pointToSegmentDistance(point, b, c)
	edgeDist3 := pointToSegmentDistance(point, c, a)

	// Calculate distances to each vertex
	vertexDist1 := point.Sub(a).Len()
	vertexDist2 := point.Sub(b).Len()
	vertexDist3 := point.Sub(c).Len()

	// Return the smallest distance
	return math.Min(math.Min(edgeDist1, edgeDist2), math.Min(edgeDist3, math.Min(vertexDist1, math.Min(vertexDist2, vertexDist3))))
}

func closestPointOnTriangle(point, a, b, c math.Vector) math.Vector {
	if maps.PointInTriangle(a, b, c, point) {
		return point
	}

	closest := closestPointOnSegment(point, a, b)
	for _, candidate := range []math.Vector{closestPointOnSegment(point, b, c), closestPointOnSegment(point, c, a)} {
		if point.Sub(candidate).Len() < point.Sub(closest).Len() {
			closest = candidate
		}
	}

	return closest
}

func normalizeAngle(a float32) float32 {
	for a <= 0 {
		a += 2 * float32(stdmath.Pi)
	}
	for a > 2*float32(stdmath.Pi) {
		a -= 2 * float32(stdmath.Pi)
	}
	return a
}

func shortestAngleDiff(from, to float32) float32 {
	diff := normalizeAngle(to) - normalizeAngle(from)

	if diff > float32(stdmath.Pi) {
		diff -= 2 * float32(stdmath.Pi)
	} else if diff < -float32(stdmath.Pi) {
		diff += 2 * float32(stdmath.Pi)
	}

	return diff
}

func pointToSegmentDistance(p, a, b math.Vector) float32 {
	return p.Sub(closestPointOnSegment(p, a, b)).Len()
}

func closestPointOnSegment(p, a, b math.Vector) math.Vector {
	ab := b.Sub(a)
	ap := p.Sub(a)

	// Project p onto ab, but limit to [0,1] to stay on the segment
	t := ap.Dot(ab) / ab.Dot(ab)
	t = math.Max(0, math.Min(1, t))

	return a.Add(ab.Muls(t))
}
