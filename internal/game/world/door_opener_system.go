package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// doorOpenerSystem opens each door while a scientist who is up and on foot is near it, and shuts it behind
// them. A locked door opens for nobody, and no door shuts on a body that is in it.
//
// Each scientist is held against the doors near them, which a grid of the doors finds, and
// not every door against every scientist: an update costs what the doors and the
// scientists do together, and not one times the other.
type doorOpenerSystem struct {
	*World

	// doors are the doors that have a body, in the order of their ids, and grid finds the
	// ones near a place by where each is among them. A door is a static body, which nothing
	// moves, so both are made again only when a door or a body has come or gone, which the
	// versions of the two collections say.
	doors          []openableDoor
	grid           *datastructures.SpatialGrid[int32]
	doorVersion    uint64
	physicsVersion uint64
	listed         bool

	// walker is the scientist whose doors are being looked for, and visit holds one door
	// against them. It is made once so that asking the grid allocates nothing.
	walker doorWalker
	visit  func(door int32, bounds math.Rect) bool

	// visitRover holds a door against a rover, and is made once like visit.
	visitRover func(door int32, bounds math.Rect) bool
}

// openableDoor is a door with what is asked of it on every update: its component, and
// where its body is, which is where it stays.
type openableDoor struct {
	entity    entity.Entity
	component *physics.PhysicsComponent
	position  math.Vector
	bounds    math.Rect

	// held is true once a scientist has been found, in the update being processed, that
	// the door is open for, and heldBy is the first of them.
	held   bool
	heldBy entity.Entity

	// refused is true while the rules of an air lock keep the door shut for a scientist who is
	// at it, which is what its component says.
	refused bool

	// playerNear is true once the player has been found, in the update being processed, within
	// reach of an operated door, and nearBy is who.
	playerNear bool
	nearBy     entity.Entity
}

// doorWalker is what a door asks of a scientist who is not in the rover: who and where they
// are, and the bounds of their body. Whether they have fallen is asked only once a door is
// near enough for it to matter.
type doorWalker struct {
	entity   entity.Entity
	position math.Vector
	bounds   math.Rect

	fallen      bool
	fallenKnown bool
}

func NewDoorOpenerSystem(ctx *World) system.System {
	s := &doorOpenerSystem{World: ctx}
	s.visit = s.hold
	s.visitRover = s.holdRover

	return s
}

// doorOpeningDistance is how near a door a scientist has to be for it to open.
const doorOpeningDistance = 50

func (s *doorOpenerSystem) Process(elapsedMs int64) {
	s.listDoors()

	// A rover door is taken from state to state first, and the bodies of its doors follow the
	// state it is in once the others are decided.
	s.stepRoverDoors(elapsedMs)

	for _, scientist := range s.ScientistCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		// A scientist in the rover is not at the door, wherever the rover is
		if _, driving := Driving(s.World, scientist); driving {
			continue
		}

		s.walkUp(scientist, physicsComponent.Body)
	}

	// A door opens for a robot as for a scientist who is up, and does not shut on one
	for _, robot := range s.RobotCollection.Entities() {
		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(robot); ok {
			s.walkUp(robot, physicsComponent.Body)
		}
	}

	// A rover that is in a door that is open holds it open, as a scientist does, and opens
	// nothing: its driver opens a door from its switch.
	for _, rover := range s.RoverCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		s.walker = doorWalker{entity: rover, position: physicsComponent.Body.Position, bounds: physicsComponent.Body.CoverBound()}
		s.grid.Query(s.walker.bounds, s.visitRover)
	}

	// A door is opened or shut once every scientist has been held against it as it was. A
	// door that is shut and would open is asked of the rules of the air locks, in the order
	// of the doors, so that a door of an air lock that opens here is seen open by the doors
	// after it. A door they refuse stays shut.
	for i := range s.doors {
		door := &s.doors[i]
		open, refused, overridden := door.held, false, false

		// A door that is operated opens when it has been asked to, unless it is locked. One that
		// a keycard overrode opens without asking the rules.
		if doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity); ok && doorComponent.Operated && doorComponent.Held && !doorComponent.Locked {
			open, overridden = true, doorComponent.Overridden
		}

		// A door of a rover door is open while its state is one a body can pass, and no rule of
		// an air lock is asked, as it is no air lock's.
		if doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity); ok {
			if rover, ok := s.roverDoorOf(doorComponent.Edge); ok && rover.State != RoverDoorDestroyed {
				open, overridden = rover.State.Passable(), true
			}
		}

		if open && !overridden && !door.component.CollisionsDisabled {
			open = s.mayOpen(door)
			refused = !open
		} else if door.playerNear && !open && !door.component.CollisionsDisabled {
			// A door of an air lock that nobody has asked to open, which the player is at and
			// the rules would not open now, is amber, so that they can see why Open is grey.
			// It is not held, and nothing is waiting for it.
			refused = s.refusesAtRest(door)
		}

		if refused != door.refused {
			door.refused = refused
			s.setRefused(door, refused)
		}

		if open != door.component.CollisionsDisabled {
			door.component.CollisionsDisabled = open
			s.announce(door, open)
		}

		door.held = false
		door.heldBy = entity.Entity{}
		door.playerNear = false
		door.nearBy = entity.Entity{}
	}
}

// refusesAtRest returns true if the door is one of an air lock, is operated and shut and not
// locked, and the rules do not let it open now, for the player who is near it.
func (s *doorOpenerSystem) refusesAtRest(door *openableDoor) bool {
	doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity)
	if !ok || !doorComponent.Operated || doorComponent.Locked {
		return false
	}

	if _, _, airLock := s.AirLockOf(doorComponent.Edge); !airLock {
		return false
	}

	return !s.MayOpen(doorComponent.Edge, door.nearBy)
}

// announce says that a door has opened or shut, once for the door and not for each of its
// bodies: the first of them speaks for it.
func (s *doorOpenerSystem) announce(door *openableDoor, open bool) {
	doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity)
	if !ok {
		return
	}

	if bodies := s.edgeBodies[doorComponent.Edge]; len(bodies) > 0 && bodies[0] != door.entity {
		return
	}

	if open {
		s.DoorOpened.Publish(DoorOpenedEvent{EdgeRef: doorComponent.Edge, By: door.heldBy})
	} else {
		s.DoorShut.Publish(DoorShutEvent{EdgeRef: doorComponent.Edge})
	}
}

// setRefused records on the component of a door whether it is kept shut by an air lock.
func (s *doorOpenerSystem) setRefused(door *openableDoor, refused bool) {
	if doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity); ok {
		doorComponent.Refused = refused
	}
}

// mayOpen returns true if the rules of the air locks let a door that is shut open for the
// scientist who is at it. A door of no air lock is not asked.
func (s *doorOpenerSystem) mayOpen(door *openableDoor) bool {
	if len(s.AirLocks()) == 0 {
		return true
	}

	doorComponent, ok := s.DoorComponentManager.GetComponent(door.entity)
	return !ok || s.MayOpen(doorComponent.Edge, door.heldBy)
}

// walkUp holds each door near a body that walks against it (hold).
func (s *doorOpenerSystem) walkUp(walker entity.Entity, body *physics.Body) {
	position := body.Position
	bounds := body.CoverBound()
	s.walker = doorWalker{entity: walker, position: position, bounds: bounds}

	// A door that this body opens or holds open either overlaps it or is within the opening
	// distance of its middle, which its own middle is inside its bounds, so its bounds touch
	// this area.
	reach := math.Vector{X: doorOpeningDistance, Y: doorOpeningDistance}
	s.grid.Query(bounds.Including(position.Sub(reach)).Including(position.Add(reach)), s.visit)
}

// hold marks a door near the scientist being looked at as open if it is open for them.
func (s *doorOpenerSystem) hold(index int32, _ math.Rect) bool {
	door := &s.doors[index]
	if door.held {
		return true
	}

	// An open door does not shut on a scientist in it, whether the door has been locked
	// since or the scientist has fallen there. One who has fallen beside a door is not on
	// their way through it, and does not hold it open.
	if door.component.CollisionsDisabled && door.bounds.Intersects(s.walker.bounds) {
		door.held, door.heldBy = true, s.walker.entity
		return true
	}

	doorComponent, hasDoor := s.DoorComponentManager.GetComponent(door.entity)

	// An operated door does not open for someone who comes near it
	if hasDoor && doorComponent.Operated {
		// The player at it is who is shown why it will not open (the refusal of the loop)
		if !door.playerNear && door.position.Sub(s.walker.position).Len() < doorOpeningDistance && slices.Contains(s.PlayerCollection.Entities(), s.walker.entity) {
			door.playerNear, door.nearBy = true, s.walker.entity
		}

		return true
	}

	if door.position.Sub(s.walker.position).Len() >= doorOpeningDistance {
		return true
	}

	if hasDoor && doorComponent.Locked {
		return true
	}

	if !s.walker.fallenKnown {
		s.walker.fallen, s.walker.fallenKnown = s.Fallen(s.walker.entity), true
	}

	if !s.walker.fallen {
		door.held, door.heldBy = true, s.walker.entity
	}

	return true
}

// holdRover keeps a door that is open and that the rover being looked at is in from shutting.
func (s *doorOpenerSystem) holdRover(index int32, _ math.Rect) bool {
	door := &s.doors[index]
	if !door.held && door.component.CollisionsDisabled && door.bounds.Intersects(s.walker.bounds) {
		door.held, door.heldBy = true, s.walker.entity
	}

	return true
}

// listDoors makes the list of the doors and the grid that finds them, unless they are those
// of the doors and bodies there are.
func (s *doorOpenerSystem) listDoors() {
	doorVersion, physicsVersion := s.DoorCollection.Version(), s.PhysicsCollection.Version()
	if s.listed && doorVersion == s.doorVersion && physicsVersion == s.physicsVersion {
		return
	}
	s.doorVersion, s.physicsVersion, s.listed = doorVersion, physicsVersion, true

	// The doors of the last list are let go of, and not only written over.
	for i := range s.doors {
		s.doors[i] = openableDoor{}
	}
	s.doors = s.doors[:0]
	area := math.BoundsOf()

	for _, entity := range s.DoorCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		bounds := component.Body.CoverBound()
		area = area.Including(bounds.Min).Including(bounds.Max)

		refused := false
		if doorComponent, ok := s.DoorComponentManager.GetComponent(entity); ok {
			refused = doorComponent.Refused
		}

		s.doors = append(s.doors, openableDoor{
			entity:    entity,
			component: component,
			position:  component.Body.Position,
			bounds:    bounds,
			refused:   refused,
		})
	}

	// A grid is made over where the doors are. It is not kept from one list to the next: a
	// list is made when the base changes, which is seldom.
	s.grid = datastructures.NewSpatialGrid[int32](area, constants.TileSize)
	for i := range s.doors {
		s.grid.Set(int32(i), s.doors[i].bounds)
	}
}
