package npc

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// robotSystem decides what each robot vacuum does, and leaves the walking to the routine and
// movement systems, which walk a robot as they do an npc. It runs before the routine system.
//
// A robot cleans room after room. With no room, it picks the nearest it may go to that it has not
// cleaned in this round (by a straight line to the nearest tile of it, and of two as near the one
// of the lower id), and is given a routine of its own of one stop, that tile, which the routine
// system walks it to. Once it is in that room it plans the sweep of the room (world.Sweep) from
// where it came in, and keeps that as its routine. When it has taken every step of the sweep the
// room is cleaned, and it picks the next; when none is left the round is over, and it begins
// another. A room that it has not got into in Tuning.Robot.TravelGiveUpMs is given up for the
// round. Being blocked is the movement system's, which re-routes it (BehaviorReroute), and a stop
// it cannot reach is the routine system's, which gives it up.
//
// A robot is always suspicious of the body the player controls (its suspicion is held at
// world.SuspicionMax), and flees that body and no other (flee). It watches nobody and raises
// nothing.
//
// A robot that has run out of health is a wreck (World.Wrecked): it lets go of everything (wreck)
// and does nothing more.
//
// It keeps no state of its own: it is on the components, and the robots are walked in the order of
// the collection.
type robotSystem struct {
	*world.World
	paths *Components
}

// NewRobotSystem returns the system that decides what the robot vacuums do.
func NewRobotSystem(ctx *world.World) system.System {
	return &robotSystem{World: ctx, paths: NewComponents(ctx)}
}

func (s *robotSystem) Process(elapsedMs int64) {
	s.divide()

	for _, e := range s.RobotCollection.Entities() {
		robot, ok := s.RobotComponentManager.GetComponent(e)
		if !ok {
			continue
		}

		routine, ok := s.RoutineComponentManager.GetComponent(e)
		if !ok {
			continue
		}

		path, ok := s.paths.GetComponent(e)
		if !ok {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e)
		if !ok {
			continue
		}

		// A wreck does nothing, and suspects nobody
		if s.Fallen(e) {
			s.wreck(e, robot, routine, path)
			continue
		}

		// It is always suspicious of whoever the player controls
		world.SetSuspicion(s.World, e, world.SuspicionMax)

		fled := robot.Fleeing
		if s.flee(e, robot, elapsedMs) {
			continue
		}

		// A robot that is calm again is sent on to the stop it was at, which it was taken away from
		if fled {
			routine.Begun = false
		}

		// A robot that fled on its way to a room gives that room up for the round: its way there
		// went by the body, which would only have it flee again. One that fled the body in the room
		// it sweeps, and has it there still, leaves the room to it until later in the round: going
		// on round it would only bring it back to the body, and a room it cannot sweep whole it
		// does not sweep at all.
		if fled && robot.Room != rooms.Outside && (!robot.Sweeping || s.controlledIn(robot.Room)) {
			robot.Cleaned = append(robot.Cleaned, robot.Room)
			s.drop(robot, routine, path)
		}

		s.clean(e, robot, routine, path, physicsComponent.Body.Position, elapsedMs)
	}
}

// divide gives each robot its section of the base (world.DivideSections), from where the robots
// are, on the first update that has a robot with none: the first update of a level that has
// robots, as the base is built. A robot made after that has the rooms divided again among every
// robot there is, a wreck among them, whose section is then not swept. The robots are taken in the
// order of the collection, which is the order they were made.
func (s *robotSystem) divide() {
	robots := s.RobotCollection.Entities()

	divided := true
	for _, e := range robots {
		if robot, ok := s.RobotComponentManager.GetComponent(e); ok && !robot.Sectioned {
			divided = false
		}
	}
	if divided {
		return
	}

	starts := make([]math.Vector, len(robots))
	for i, e := range robots {
		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e); ok {
			starts[i] = physicsComponent.Body.Position
		}
	}

	sections := world.DivideSections(s.World, starts, s.RobotMayEnter)
	for i, e := range robots {
		if robot, ok := s.RobotComponentManager.GetComponent(e); ok {
			robot.Section, robot.Sectioned = sections[i], true
		}
	}
}

// flee decides whether a robot flees, and returns true while it does. It flees only the body the
// player controls, while that is up and it sees it within Tuning.Robot.FleeReach, with eyes all
// round, and goes on fleeing until it does not see it within CalmReach. Another infected scientist
// is nothing to it. Its routine is held while it flees (the routine system leaves it alone), and the
// movement system takes it away.
//
// A robot that is cornered, which has got no further from the body for Tuning.Robot.CorneredMs
// (by more than corneredGain), is calm where it is (RobotComponent.Cornered): it cannot get to
// CalmReach, and would otherwise flee for as long as the body stood there. It goes back to its sweep,
// and flees that body again only once it has been out of CalmReach or out of sight.
func (s *robotSystem) flee(e entity.Entity, robot *world.RobotComponent, elapsedMs int64) bool {
	tuning := &s.Tuning.Robot

	reach := tuning.FleeReach
	if robot.Fleeing || robot.Cornered {
		reach = tuning.CalmReach
	}

	from, distance, ok := s.controlledInReach(e, reach)

	switch {
	case !ok:
		robot.FleeingFrom, robot.Cornered = entity.Entity{}, false
	case robot.Cornered:
		ok = false
	case !robot.Fleeing:
		robot.FleeingFrom, robot.FleeFurthest, robot.FleeStuckMs = from, distance, 0
	case distance > robot.FleeFurthest+corneredGain:
		robot.FleeFurthest, robot.FleeStuckMs = distance, 0
	default:
		robot.FleeStuckMs += elapsedMs
		if robot.FleeStuckMs >= tuning.CorneredMs {
			ok, robot.FleeingFrom, robot.Cornered = false, entity.Entity{}, true
		}
	}

	robot.Fleeing = ok

	return ok
}

// corneredGain is how much further from the body it flees a robot has to get, in units, for it to
// be getting away and not cornered.
const corneredGain = 4

// controlledInReach returns the body the player controls, and how far it is, if it is up and a robot
// sees it within a reach.
func (s *robotSystem) controlledInReach(e entity.Entity, reach float32) (entity.Entity, float32, bool) {
	controlled, ok := s.Controlled()
	if !ok || s.Fallen(controlled) {
		return entity.Entity{}, 0, false
	}

	body, ok := s.PhysicsComponentManager.GetComponent(e)
	if !ok {
		return entity.Entity{}, 0, false
	}

	other, ok := s.PhysicsComponentManager.GetComponent(controlled)
	if !ok {
		return entity.Entity{}, 0, false
	}

	distance := other.Body.Position.Sub(body.Body.Position).Len()
	if distance > reach || !s.Sees(e, controlled, reach, stdmath.Pi) {
		return entity.Entity{}, 0, false
	}

	return controlled, distance, true
}

// wreck has a robot that has been destroyed let go of everything it was doing: it flees nothing,
// cleans no room, keeps no routine, and suspects nobody. The movement system lays it to rest where
// it lies, as it does a fallen npc.
func (s *robotSystem) wreck(e entity.Entity, robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent) {
	robot.Fleeing, robot.FleeingFrom, robot.WaitMs = false, entity.Entity{}, 0
	if robot.Room != rooms.Outside || routine.Own != nil {
		s.drop(robot, routine, path)
	}

	world.SetSuspicion(s.World, e, 0)
}

// clean takes one robot through an update of its cleaning.
func (s *robotSystem) clean(e entity.Entity, robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector, elapsedMs int64) {
	// A room that a breach has merged into another is gone
	if robot.Room != rooms.Outside {
		if _, ok := s.Rooms.Room(robot.Room); !ok {
			s.drop(robot, routine, path)
		}
	}

	switch {
	case robot.Room != rooms.Outside && robot.Sweeping:
		s.skipBlocked(e, robot, routine, path, position)
		if routine.Own == nil || routine.Taken-robot.TakenAtStart < int64(len(routine.Own.Steps)) {
			return
		}

		robot.Cleaned = append(robot.Cleaned, robot.Room)
		s.drop(robot, routine, path)

	case robot.Room != rooms.Outside:
		if s.Rooms.AtPoint(position) == robot.Room {
			s.sweep(robot, routine, path, position)
			return
		}

		robot.GoingMs += elapsedMs
		if robot.GoingMs < s.Tuning.Robot.TravelGiveUpMs {
			return
		}

		robot.Cleaned = append(robot.Cleaned, robot.Room)
		s.drop(robot, routine, path)
	}

	if robot.WaitMs > 0 {
		robot.WaitMs -= elapsedMs
		return
	}

	s.next(robot, routine, path, position)
}

// skipBlocked has a robot that sweeps go on past the stops of its sweep, from the one it is at, that
// it cannot get to now, to the next in the order of the snake that it can: a stop with a body standing
// on it (occupied), the stop it has got no nearer to for Tuning.Robot.SkipStuckMs, and one whose walk
// ended short of it, where the routine system would send it again and again. A tile it leaves out is
// swept the next time the room is. It goes on round the body or across the room by the walk to the
// next stop, as the routine's walk takes it to any.
func (s *robotSystem) skipBlocked(e entity.Entity, robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector) {
	if routine.Own == nil {
		return
	}

	// Only the stop it was sent to can it have been stuck on the way to, or fallen short of
	first := true
	for routine.Taken-robot.TakenAtStart < int64(len(routine.Own.Steps)) {
		stop := routine.Own.StopAt(routine.Cursor)
		middle := maps.TileCenter(stop.Tile.Row, stop.Tile.Col)

		blocked := s.occupied(e, middle)
		if first && routine.Begun {
			sent := path.Target == &routine.Target
			blocked = blocked ||
				(sent && path.StuckMs >= s.Tuning.Robot.SkipStuckMs) ||
				(path.Target == nil && position.Sub(middle).Len() > s.Tuning.Routines.AtStopRadius)
		}
		if !blocked {
			return
		}

		if path.Target == &routine.Target {
			path.Target = nil
		}
		routine.Next(routine.Own)
		first = false
	}
}

// occupied returns true if a body other than a robot's own stands at rest on the middle of a tile,
// near enough that the robot cannot come to it: a scientist, up or fallen, or another robot.
func (s *robotSystem) occupied(self entity.Entity, middle math.Vector) bool {
	for _, collection := range [...][]entity.Entity{s.ScientistCollection.Entities(), s.RobotCollection.Entities()} {
		for _, other := range collection {
			if other == self {
				continue
			}

			body, ok := s.PhysicsComponentManager.GetComponent(other)
			if ok && !body.CollisionsDisabled && body.Body.LinearVelocity.Len() < constants.RestingSpeed && body.Body.Position.Sub(middle).Len() < occupiedReach {
				return true
			}
		}
	}

	return false
}

// occupiedReach is how near the middle of a tile the middle of a body at rest is to be on it, in
// units: near enough that a robot's body cannot come to the middle past it.
const occupiedReach = constants.AgentRadius + constants.RobotApothem

// controlledIn returns true if the body the player controls is up and in a room.
func (s *robotSystem) controlledIn(room rooms.ID) bool {
	controlled, ok := s.Controlled()
	if !ok || s.Fallen(controlled) {
		return false
	}

	body, ok := s.PhysicsComponentManager.GetComponent(controlled)

	return ok && s.Rooms.AtPoint(body.Body.Position) == room
}

// robotWaitMs is how long a robot that has no room to go to waits before it looks again, so that
// it does not look on every update.
const robotWaitMs = 1000

// next picks the room a robot goes to next and sends it there, or has it sweep the room it is in
// if that is the one. With none left in the round it begins another, and with none at all it
// waits.
func (s *robotSystem) next(robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector) {
	room, tile, ok := s.nearestRoom(robot, path, position)
	if !ok && len(robot.Cleaned) > 0 {
		robot.Cleaned = robot.Cleaned[:0]
		room, tile, ok = s.nearestRoom(robot, path, position)
	}

	if !ok {
		robot.WaitMs = robotWaitMs
		return
	}

	robot.Room, robot.Sweeping, robot.GoingMs = room, false, 0
	if s.Rooms.AtPoint(position) == room {
		s.sweep(robot, routine, path, position)
		return
	}

	s.give(robot, routine, path, world.Routine{Steps: []world.Step{{Stop: world.Stop{Name: "next room", Tile: tile}}}})
}

// nearestRoom returns the room a robot goes to next, and the tile of it that it goes to. A room that
// the body the player controls is in is not one: the robot would only flee it there.
func (s *robotSystem) nearestRoom(robot *world.RobotComponent, path *PathfindingComponent, position math.Vector) (rooms.ID, maps.Tile, bool) {
	var (
		best         rooms.ID
		bestTile     maps.Tile
		bestDistance float32
		found        bool
	)

	for _, room := range s.Rooms.Rooms() {
		if !slices.Contains(robot.Section, room.ID) || slices.Contains(robot.Cleaned, room.ID) || (path.CanEnter != nil && !path.CanEnter(room.ID)) || s.controlledIn(room.ID) {
			continue
		}

		tile, distance, ok := world.NearestTile(s.World, room.ID, position)
		if !ok || (found && distance >= bestDistance) {
			continue
		}

		if _, ok := s.Rooms.Route(position, maps.TileCenter(tile.Row, tile.Col), path.CanEnter); !ok {
			continue
		}

		best, bestTile, bestDistance, found = room.ID, tile, distance, true
	}

	return best, bestTile, found
}

// sweep has a robot that is in the room it is to clean plan the sweep of it from where it is, and
// keep it as its routine.
func (s *robotSystem) sweep(robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector) {
	plan, ok := world.Sweep(s.World, robot.Room, position)
	if !ok {
		robot.Cleaned = append(robot.Cleaned, robot.Room)
		s.drop(robot, routine, path)
		return
	}

	robot.Sweeping = true
	s.give(robot, routine, path, plan)
}

// give has a robot keep a routine of its own from its first step.
func (s *robotSystem) give(robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, plan world.Routine) {
	if path.Target == &routine.Target {
		path.Target = nil
	}

	routine.Own = &plan
	routine.Reset(&plan)
	robot.TakenAtStart = routine.Taken
}

// drop has a robot let go of the room it was cleaning or going to, and of its routine.
func (s *robotSystem) drop(robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent) {
	if path.Target == &routine.Target {
		path.Target = nil
	}

	robot.Room, robot.Sweeping, robot.GoingMs = rooms.Outside, false, 0
	routine.Own = nil
}
