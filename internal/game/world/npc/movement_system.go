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

	// taken and candidates are scratch space for the places that destination weighs, kept
	// from one npc to the next.
	taken      []math.Vector
	candidates []destinationCandidate
	rings      []navmesh.Bound

	// reach is scratch space for the neighbors near enough to the npc being moved for it to
	// meet soon (withinReach).
	reach []avoidanceNeighbor

	// approaches is scratch space for the approaches of the npc being moved to those
	// neighbors (approachesTo).
	approaches []approach

	// legs and lanePath are scratch space for the lanes that the route of the npc being
	// moved goes through next, and for its path from where it stands.
	legs     []navmesh.LaneLeg
	lanePath []math.Vector

	// asked is, for each body that npcs are asking to move, the npcs that it has stopped
	// for long enough, the longest first. It is made afresh on every update (askers).
	// askedBodies is its keys in the order they were met, and askerSlices keeps the slices
	// it was made of from one update to the next.
	asked       map[entity.Entity][]entity.Entity
	askedBodies []entity.Entity
	askerSlices [][]entity.Entity

	// crowd is the bodies that an npc keeps clear of, its own among them, gathered once at
	// the start of an update, and finds the ones near a place.
	crowd *crowd
}

func NewMovementSystem(ctx *world.World) system.System {
	return newMovementSystem(ctx)
}

// Init has the system take over the body that the player leaves, have an npc that becomes wary
// react, and send an npc to answer an alarm that is raised.
func (s *npcMovementSystem) Init() {
	s.EntityPossessed.Subscribe(s.onPossessed)
	s.NpcWary.Subscribe(s.onWary)
	s.AlarmRaised.Subscribe(s.onAlarmRaised)
}

// onPossessed sets the body the player left down as an npc with no order, standing where it was
// left, and the body they entered goes without the order it had. The player's first body was not
// made by Create, and has no pathfinding component until now: the level places the player by a
// position alone, so it gets BehaviorReroute, the behavior most of the level's npcs have.
func (s *npcMovementSystem) onPossessed(e world.EntityPossessedEvent) {
	if path, ok := s.PathfindingComponentManager.GetComponent(e.To); ok {
		path.Reset()
	}

	// The body entered answers no alarm
	if answer, ok := s.AnswerComponentManager.GetComponent(e.To); ok {
		s.dropAnswer(e.To, answer, nil)
	}

	if path, ok := s.PathfindingComponentManager.GetComponent(e.From); ok {
		path.Reset()
	} else {
		s.PathfindingComponentManager.AddComponent(e.From, newPathfindingComponent(BehaviorReroute))
	}
}

func newMovementSystem(ctx *world.World) *npcMovementSystem {
	s := &npcMovementSystem{World: ctx, PathfindingComponentManager: NewComponents(ctx), lanes: newLaneReservations(&ctx.Tuning.Lanes), crowd: newCrowd()}
	s.unlocked = func(node int) bool { return !ctx.NodeLocked(node) }

	return s
}

func (s *npcMovementSystem) Process(elapsedMs int64) {
	// A lane is known by its number in the mesh, and a mesh that has been built again
	// numbers them afresh, so what was held of the old one means nothing now.
	if s.navigation != s.World.Navigation() {
		s.navigation = s.World.Navigation()
		s.lanes = newLaneReservations(&s.Tuning.Lanes)

		for _, entity := range s.NpcCollection.Entities() {
			if path, ok := s.PathfindingComponentManager.GetComponent(entity); ok {
				path.laneRetreat = -1
			}
		}
	}

	s.answers(elapsedMs)

	askers := s.askers()
	s.lanes.advance()
	s.gatherScientists()

	for _, entity := range s.NpcCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		pathfindingComponent, ok := s.PathfindingComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		// A robot that flees goes away from the body the player controls, and its order waits
		if from, fleeing := world.Fleeing(s.World, entity); fleeing {
			s.flee(physicsComponent.Body, pathfindingComponent, from, elapsedMs)
			s.errand(entity, pathfindingComponent, elapsedMs)
			s.crowd.sped(physicsComponent.Body.LinearVelocity)
			continue
		}

		// A watching npc stands and faces the body it suspects, and its order waits: the
		// work it was walking to, and the doors it asked for, are not gone on with
		if subject, watching := s.watching(entity); watching {
			s.watch(physicsComponent.Body, pathfindingComponent, subject, elapsedMs)
			s.errand(entity, pathfindingComponent, elapsedMs)
			s.crowd.sped(physicsComponent.Body.LinearVelocity)
			continue
		}

		// An answerer that has arrived stands at the alarm and looks all round
		if s.looking(entity) {
			s.look(physicsComponent.Body, pathfindingComponent, elapsedMs)
			s.door(entity, pathfindingComponent)
			s.errand(entity, pathfindingComponent, elapsedMs)
			s.crowd.sped(physicsComponent.Body.LinearVelocity)
			continue
		}

		s.move(entity, physicsComponent.Body, pathfindingComponent, askers, elapsedMs)
		s.work(entity, pathfindingComponent, elapsedMs)
		s.errand(entity, pathfindingComponent, elapsedMs)
		s.door(entity, pathfindingComponent)

		// The npcs moved after this one may meet it at the speed it now has.
		s.crowd.sped(physicsComponent.Body.LinearVelocity)
	}
}

// move takes one npc through an update.
func (s *npcMovementSystem) move(entity entity.Entity, body *physics.Body, path *PathfindingComponent, askers map[entity.Entity][]entity.Entity, elapsedMs int64) {
	// A burst of air carries off a body that is standing or lying still, which is
	// braked against it where it would otherwise be stopped dead.
	swept := s.Swept(body.Position)

	if s.Fallen(entity) {
		velocity := body.LinearVelocity
		layToRest(body, path)

		if swept {
			body.LinearVelocity = velocity
			walking.BrakeBody(body, elapsedMs)
		}
		return
	}

	u := &npcUpdate{
		s:         s,
		entity:    entity,
		body:      body,
		path:      path,
		position:  body.Position,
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
		return
	}

	// The waypoint is where the npc is headed for the whole of the update, whatever
	// becomes of its path along the way
	waypoint := u.path.Waypoints[0]

	preferred, by, blocked := u.avoidBodies(u.approachVelocity(waypoint))
	preferred = u.lean(preferred, blocked)
	by, blocked = u.laneBlocker(by, blocked)

	u.updateBlocked(by, blocked)
	u.steer(preferred)
	u.turn()
	u.checkArrival(waypoint)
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

// gatherScientists finds the scientists that can be run into, and their bodies, for the
// update that is starting, and files them by where they are.
func (s *npcMovementSystem) gatherScientists() {
	s.crowd.reset()

	for _, scientist := range s.ScientistCollection.Entities() {
		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(scientist); ok && !physicsComponent.CollisionsDisabled {
			s.crowd.add(scientist, physicsComponent.Body)
		}
	}

	// A robot is kept clear of as a scientist is, and the crowd is kept in the order of the ids
	if robots := s.RobotCollection.Entities(); len(robots) > 0 {
		for _, robot := range robots {
			if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(robot); ok {
				s.crowd.add(robot, physicsComponent.Body)
			}
		}

		s.crowd.sortByID()
	}

	s.crowd.file()
}
