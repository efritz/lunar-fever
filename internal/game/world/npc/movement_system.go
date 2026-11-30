package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
)

type npcMovementSystem struct {
	*world.World
	PathfindingComponentManager *Components

	lanes *laneReservations

	// unlocked says which nodes of the navigation graph are not doorways with a locked door,
	// which are the nodes that an npc that may enter every room plans its way through. It
	// is made once so that asking for it on every update allocates nothing.
	unlocked func(node int) bool

	// navigation is the build of the mesh that the lanes held are lanes of.
	navigation int

	// nearby is scratch space for the triangles of the navigation mesh within reach of the
	// npc being moved, kept from one npc to the next to save allocating it.
	nearby []navmesh.Bound
}

func NewMovementSystem(ctx *world.World) system.System {
	return newMovementSystem(ctx)
}

func newMovementSystem(ctx *world.World) *npcMovementSystem {
	s := &npcMovementSystem{World: ctx, PathfindingComponentManager: NewComponents(ctx), lanes: newLaneReservations()}
	s.unlocked = func(node int) bool { return !ctx.NodeLocked(node) }

	return s
}

func (s *npcMovementSystem) Process(elapsedMs int64) {
	// A lane is known by its number in the mesh, and a mesh that has been built again
	// numbers them afresh, so what was held of the old one means nothing now.
	if s.navigation != s.World.Navigation() {
		s.navigation = s.World.Navigation()
		s.lanes = newLaneReservations()

		for _, entity := range s.NpcCollection.Entities() {
			if path, ok := s.PathfindingComponentManager.GetComponent(entity); ok {
				path.laneRetreat = -1
			}
		}
	}

	askers := s.askers()
	s.lanes.advance()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		// A burst of air carries off a body that is standing or lying still, which is
		// braked against it where it would otherwise be stopped dead.
		swept := s.Swept(physicsComponent.Body.Position)

		if s.Fallen(entity) {
			velocity := physicsComponent.Body.LinearVelocity
			layToRest(physicsComponent.Body, pathfindingComponent)

			if swept {
				physicsComponent.Body.LinearVelocity = velocity
				walking.BrakeBody(physicsComponent.Body, elapsedMs)
			}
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
			if swept {
				walking.BrakeBody(u.body, elapsedMs)
			} else {
				u.body.LinearVelocity = math.Vector{0, 0}
			}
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

// layToRest stops an npc that has fallen where it lies. It gives up wherever it was going,
// and whatever it is told from then on: it has no target, no spot it is stepping aside to,
// and nothing it is waiting for, so that the npcs around it treat it as a body in their way
// and not as one that will move.
func layToRest(body *physics.Body, path *PathfindingComponent) {
	body.LinearVelocity = math.Vector{0, 0}
	body.AngularVelocity = 0

	path.Target = nil
	path.Waypoints = nil
	path.destination.position = nil
	path.stepAside.position = nil
	path.stepAside.forLane = false
	path.laneRetreat = -1
	path.BlockedMs = 0
	path.StuckMs = 0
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
