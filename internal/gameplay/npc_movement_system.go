package gameplay

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

type npcMovementSystem struct {
	*GameContext
	lanes laneReservations
}

func NewNpcMovementSystem(ctx *GameContext) system.System {
	return &npcMovementSystem{GameContext: ctx}
}

func (s *npcMovementSystem) Init() {}
func (s *npcMovementSystem) Exit() {}

func (s *npcMovementSystem) Process(elapsedMs int64) {
	mx := s.Camera.Unprojectx(float32(s.Mouse.X()))
	my := s.Camera.UnprojectY(float32(s.Mouse.Y()))

	// The triangles of the navigation mesh within reach of the npc being moved
	var nearby []maps.Bound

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

		if s.Mouse.LeftButtonNewlyDown() {
			target := math.Vector{mx, my}
			pathfindingComponent.Target = &target
		}

		neighbors := s.neighbors(entity)
		releaseSpots(pathfindingComponent, neighbors, elapsedMs)

		// An npc with nowhere to go moves out of the way of one that it has stopped
		pathfindingComponent.stepAsideCooldownMs = max(0, pathfindingComponent.stepAsideCooldownMs-elapsedMs)

		// Several npcs sent to one target each walk to a place of their own near it
		position := physicsComponent.Body.Position
		pathfindingComponent.destinationCooldownMs = max(0, pathfindingComponent.destinationCooldownMs-elapsedMs)

		if target := pathfindingComponent.Target; target == nil {
			pathfindingComponent.destination = nil
			pathfindingComponent.StuckMs = 0
		} else {
			retargeted := pathfindingComponent.destination == nil || pathfindingComponent.destinationTarget != *target
			occupied := !retargeted && pathfindingComponent.destinationCooldownMs == 0 && s.destinationOccupied(*pathfindingComponent.destination, neighbors)

			if retargeted || occupied {
				destination := s.destination(entity, position, *target, neighbors)
				pathfindingComponent.destination = &destination
				pathfindingComponent.destinationTarget = *target
				pathfindingComponent.destinationCooldownMs = destinationCooldownMs
			}

			// An npc that has not left the place where it last got somewhere is stuck
			if retargeted || position.Sub(pathfindingComponent.stuckAnchor).Len() > stuckRadius {
				pathfindingComponent.stuckAnchor = position
				pathfindingComponent.StuckMs = 0
			} else {
				pathfindingComponent.StuckMs += elapsedMs
			}
		}

		goal := pathfindingComponent.destination
		if goal != nil {
			// One with somewhere to go only steps aside for an npc coming out of a lane
			if !pathfindingComponent.stepAsideForLane {
				pathfindingComponent.stepAside = nil
			}
			if pathfindingComponent.stepAside != nil {
				goal = pathfindingComponent.stepAside
			}
		} else {
			pathfindingComponent.stepAsideForLane = false
			if asker, ok := askers[entity]; ok && pathfindingComponent.stepAside == nil && pathfindingComponent.stepAsideCooldownMs == 0 && s.canStepAside(entity, pathfindingComponent) {
				if point, ok := s.stepAsidePoint(position, asker, neighbors); ok {
					pathfindingComponent.stepAside = &point
				}
				pathfindingComponent.stepAsideCooldownMs = stepAsideCooldownMs
			}

			goal = pathfindingComponent.stepAside
		}

		// Whether the npc is waiting for another to come out of a lane, and which one
		waitingForLane, laneHolderID := false, int64(0)

		steppingAside := goal != nil && goal == pathfindingComponent.stepAside

		if goal != nil {
			// Stay away from the places where the npc found its way blocked. If that leaves no
			// way to the target, take the shortest way and wait at whatever blocks it.
			pathfindingComponent.laneRetreat = -1
			waypoints, route, ok := s.plan(position, *goal, pathfindingComponent.blockedSpots)
			if !ok && len(pathfindingComponent.blockedSpots) > 0 {
				waypoints, route, ok = s.plan(position, *goal, nil)
			}

			if ok {
				pathfindingComponent.Waypoints = waypoints

				// Claim the lane that the path goes through next, or wait short of it while
				// others are coming through the other way
				if crossing, ok := s.lanes.lanes.next(route); ok {
					path := append([]math.Vector{position}, waypoints...)
					distance := float32(0)
					if !crossing.inside {
						distance = distanceAlong(path, crossing.entry)
					}

					if distance <= laneRequestDistance {
						// An npc that gives way waits for any npc coming the other way. One that
						// does not takes turns with the others that do not: it waits for one coming
						// the other way, and for one about to go in ahead of it.
						firm := !pathfindingComponent.Behavior.givesWay()
						counts := s.holdsLane
						if firm {
							counts = s.holdsFirm
						}

						holder, opposed := s.lanes.opposing(entity, position, crossing, counts)
						if !opposed && firm && !crossing.inside {
							holder, opposed = s.lanes.ahead(entity, position, crossing, counts)
						}
						wait := opposed && !crossing.inside && !s.lanes.holds(entity, crossing.legs[0].lane)

						// An npc that waits where it stops the one it is waiting for would wait
						// forever. It goes on if that takes it away from the other npc, and
						// otherwise gets out of its way.
						if holderPosition, stopped := s.stoppedBy(holder, entity); wait && stopped && !steppingAside && len(waypoints) > 0 {
							if waypoints[0].Sub(position).Dot(holderPosition.Sub(position)) <= 0 {
								wait = false
							} else if pathfindingComponent.stepAsideCooldownMs == 0 && s.canStepAside(entity, pathfindingComponent) {
								if point, ok := s.stepAsidePoint(position, holder, neighbors); ok {
									pathfindingComponent.stepAside = &point
									pathfindingComponent.stepAsideForLane = true
								}
								pathfindingComponent.stepAsideCooldownMs = stepAsideCooldownMs
							}
						}

						if wait {
							waitingForLane, laneHolderID = true, holder.ID
							pathfindingComponent.Waypoints = truncatePath(path, math.Max(0, distance-laneStandoff))
						} else {
							s.lanes.claim(entity, position, crossing)
						}

						if crossing.inside {
							retreat, ok := s.lanes.retreat(entity, crossing.legs[0].lane, position)
							if !ok {
								retreat = stdmath.MaxFloat32
							}
							pathfindingComponent.laneRetreat = retreat
						}
					}
				}

				// Two npcs that have stopped for each other get nowhere, and two that meet in
				// a lane cannot pass. One of them gets out of the way and lets the other by.
				if !steppingAside && pathfindingComponent.Target != nil && pathfindingComponent.stepAsideCooldownMs == 0 && s.yields(entity, pathfindingComponent) {
					if point, ok := s.stepAsidePoint(position, pathfindingComponent.BlockedBy, neighbors); ok {
						pathfindingComponent.stepAside = &point
						pathfindingComponent.stepAsideForLane = true
					}
					pathfindingComponent.stepAsideCooldownMs = stepAsideCooldownMs
				}
			} else {
				// The target is unreachable; give up rather than walking straight at it
				if !steppingAside {
					pathfindingComponent.Target = nil
				}
				pathfindingComponent.stepAside = nil
				pathfindingComponent.Waypoints = nil
			}
		} else {
			pathfindingComponent.laneRetreat = -1
			pathfindingComponent.Waypoints = nil
		}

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

			// A body at rest within reach of an npc's target is standing on it, and
			// occupiedTargetMargin is how far short of touching that body the npc may come to
			// rest and have arrived.
			occupiedTargetMargin = float32(40.0)

			// An npc that avoidance has slowed to less than impededSpeedFactor of the speed it
			// wants to go at is stopped by the body in its way.
			impededSpeedFactor = float32(0.5)
		)

		dt := float32(elapsedMs) / 1000.0

		if len(pathfindingComponent.Waypoints) > 0 {
			waypoint := pathfindingComponent.Waypoints[0]
			toWaypoint := waypoint.Sub(position)
			speed := desiredSpeed

			if len(pathfindingComponent.Waypoints) == 1 {
				// Slow down on the way in to the target
				if distance := toWaypoint.Len(); distance < slowingRadius {
					speed *= distance / slowingRadius
				}
			} else if distance := toWaypoint.Len(); distance < cornerRadius {
				afterCorner := pathfindingComponent.Waypoints[1].Sub(waypoint)
				alignment := toWaypoint.Normalize().Dot(afterCorner.Normalize())
				cornerFactor := math.Max(minCornerSpeedFactor, alignment)
				speed *= cornerFactor + (1-cornerFactor)*(distance/cornerRadius)
			}

			preferred := toWaypoint.Normalize().Muls(speed)

			// The velocity that the npc settles at if nothing is in its way
			cruiseFactor := steeringGain / (steeringGain + physics.LinearDamping)
			cruise := preferred.Muls(cruiseFactor)

			// The index of the neighbor that has stopped the npc, if any
			blocker := -1

			if pathfindingComponent.Behavior != NpcBehaviorShove {
				nearby = s.nearbyTriangles(position, nearby[:0])
				walkable := func(point math.Vector) bool {
					for _, bound := range nearby {
						if pointToTriangleDistance(point, bound.Vertices[0], bound.Vertices[1], bound.Vertices[2]) <= walkableTolerance {
							return true
						}
					}

					return false
				}

				avoiding := avoid(
					position, physicsComponent.Body.LinearVelocity, preferred,
					neighbors, walkable,
					pathfindingComponent.Behavior != NpcBehaviorHold,
					desiredSpeed, cruiseFactor,
				)

				if avoiding.Len() < impededSpeedFactor*preferred.Len() {
					_, blocker = firstCollision(position, cruise, neighbors)
				}
				preferred = avoiding
			}

			// An npc that is making less than half its speed with a body right in front of it is
			// stopped by that body, whether it is pushing against the body or being pushed back
			if blocker < 0 && physicsComponent.Body.LinearVelocity.Len() < impededSpeedFactor*cruise.Len() {
				if t, i := firstCollision(position, cruise, neighbors); t <= avoidanceMinTimeMs {
					blocker = i
				}
			}

			// An npc that walks into bodies leans to its right once one has stopped it, so that
			// two of them pushing against each other slide past instead of staying nose to nose
			if pathfindingComponent.Behavior == NpcBehaviorShove && blocker >= 0 && pathfindingComponent.BlockedMs >= shoveLeanDelayMs {
				sin, cos := math.Sin32(shoveLeanAngle), math.Cos32(shoveLeanAngle)
				lean := math.Vector{X: preferred.X*cos - preferred.Y*sin, Y: preferred.X*sin + preferred.Y*cos}
				nearby = s.nearbyTriangles(position, nearby[:0])
				if onMesh(nearby, position.Add(lean.Normalize().Muls(avoidanceLookahead))) {
					preferred = lean
				}
			}

			// An npc waiting for a lane is stopped by the npc that is coming through it
			if blocker < 0 && waitingForLane {
				for i, neighbor := range neighbors {
					if neighbor.Entity.ID == laneHolderID {
						blocker = i
					}
				}
			}

			if blocker < 0 {
				pathfindingComponent.BlockedMs = 0
			} else {
				by := neighbors[blocker]
				if pathfindingComponent.BlockedBy != by.Entity {
					pathfindingComponent.BlockedMs = 0
				}

				previousMs := pathfindingComponent.BlockedMs
				pathfindingComponent.BlockedMs += elapsedMs
				pathfindingComponent.BlockedBy = by.Entity

				// Each time its patience runs out, an npc that reroutes gives up on getting past
				// a body that is not going anywhere. A body that is moving is left to avoidance.
				patience := pathfindingComponent.patience()
				outOfPatience := pathfindingComponent.BlockedMs/patience > previousMs/patience

				if !steppingAside && pathfindingComponent.BlockedMs >= settlePatience*patience && s.standing(by) && by.Position.Sub(*goal).Len() < settleRadius {
					// A body with nowhere to go is in the way this close to where the npc was
					// going, so this is as close as it gets
					pathfindingComponent.Target = nil
				}

				if steppingAside {
					// An npc stepping aside that cannot get to where it was going stays put
					if outOfPatience {
						pathfindingComponent.stepAside = nil
					}
				} else if pathfindingComponent.Behavior == NpcBehaviorReroute && outOfPatience && by.Velocity.Len() < restingSpeed && !s.waitsFor(entity, by.Entity) {
					blockSpot(pathfindingComponent, by.Position)
				}
			}

			manager := NewSteeringManager(maxForce)
			manager.AddBehavior(&VelocityMatch{
				Velocity: &physicsComponent.Body.LinearVelocity,
				Desired:  preferred,
			}, steeringGain)

			physicsComponent.Body.LinearVelocity = physicsComponent.Body.LinearVelocity.Add(manager.Calculate().Muls(dt))

			if speed := physicsComponent.Body.LinearVelocity.Len(); speed > maxSpeed {
				physicsComponent.Body.LinearVelocity = physicsComponent.Body.LinearVelocity.Normalize().Muls(maxSpeed)
			}

			if v := physicsComponent.Body.LinearVelocity; v.Len() > 0.0001 {
				targetAngle := math.Atan232(v.Y, v.X)
				if targetAngle < 0 {
					targetAngle = (2 * stdmath.Pi) - (-targetAngle)
				}
				targetAngle += float32(stdmath.Pi / 2) // sprites face up at zero rotation

				maxDelta := maxTurnRate * dt
				current := physicsComponent.Body.Orient
				delta := shortestAngleDiff(current, targetAngle)
				if delta > maxDelta {
					delta = maxDelta
				} else if delta < -maxDelta {
					delta = -maxDelta
				}
				newAngle := normalizeAngle(current + delta)
				if physicsComponent.Body.Orient != newAngle {
					physicsComponent.Body.SetOrient(newAngle)
				}
			}

			if len(pathfindingComponent.Waypoints) == 1 && !waitingForLane {
				arrivalRadius := float32(30)
				if steppingAside {
					arrivalRadius = stepAsideArrivalRadius
				}
				arrived := waypoint.Sub(physicsComponent.Body.Position).Len() < arrivalRadius

				// An npc that keeps clear of other bodies cannot reach a target that one of them
				// is standing on. It has arrived once it has stopped for that body.
				if pathfindingComponent.Behavior != NpcBehaviorShove && physicsComponent.Body.LinearVelocity.Len() < restingSpeed {
					for _, neighbor := range neighbors {
						occupied := neighbor.Position.Sub(waypoint).Len() < avoidanceRadius && neighbor.Velocity.Len() < restingSpeed
						if occupied && neighbor.Position.Sub(physicsComponent.Body.Position).Len() < avoidanceRadius+occupiedTargetMargin {
							arrived = true
						}
					}
				}

				if arrived {
					if !steppingAside {
						pathfindingComponent.Target = nil
					}
					pathfindingComponent.stepAside = nil
				}
			}
		} else {
			physicsComponent.Body.LinearVelocity = math.Vector{0, 0}
			pathfindingComponent.BlockedMs = 0
		}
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
	return ok && !component.Behavior.givesWay() && !component.Stuck()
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

	if !other.Behavior.stepsAside() || (other.stepAsideForLane && other.stepAside != nil) {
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

	return component.Behavior.stepsAside()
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

	return other.Behavior == NpcBehaviorReroute && other.BlockedMs > 0 && other.BlockedBy == npc && npc.ID < blocker.ID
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
