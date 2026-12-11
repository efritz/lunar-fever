package npc

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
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
// world.SuspicionMax), and flees the infected (flee). It watches nobody and raises nothing.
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

		// It is always suspicious of whoever the player controls
		world.SetSuspicion(s.World, e, world.SuspicionMax)

		if s.flee(e, robot) {
			continue
		}

		s.clean(robot, routine, path, physicsComponent.Body.Position, elapsedMs)
	}
}

// flee decides whether a robot flees, and from whom, and returns true while it does. It flees the
// nearest infected scientist that is up, or the body the player controls, that it sees within
// Tuning.Robot.FleeReach, with eyes all round, and goes on fleeing until it sees none within
// CalmReach. Its routine is held while it flees (the routine system leaves it alone), and the
// movement system takes it away.
func (s *robotSystem) flee(e entity.Entity, robot *world.RobotComponent) bool {
	tuning := &s.Tuning.Robot

	reach := tuning.FleeReach
	if robot.Fleeing {
		reach = tuning.CalmReach
	}

	from, ok := s.nearestInfected(e, reach)
	robot.Fleeing, robot.FleeingFrom = ok, from

	return ok
}

// nearestInfected returns the nearest infected body that a robot sees within a reach: an infected
// scientist that is up, or the body that the player controls. Of two as near, it is the first in the
// order of the scientists.
func (s *robotSystem) nearestInfected(e entity.Entity, reach float32) (entity.Entity, bool) {
	body, ok := s.PhysicsComponentManager.GetComponent(e)
	if !ok {
		return entity.Entity{}, false
	}

	controlled, hasControlled := s.Controlled()

	var best entity.Entity
	bestDistance, found := float32(0), false
	for _, scientist := range s.ScientistCollection.Entities() {
		if s.Fallen(scientist) || (!s.Infected(scientist) && (!hasControlled || scientist != controlled)) {
			continue
		}

		other, ok := s.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		distance := other.Body.Position.Sub(body.Body.Position).Len()
		if distance > reach || (found && distance >= bestDistance) || !s.Sees(e, scientist, reach, stdmath.Pi) {
			continue
		}

		best, bestDistance, found = scientist, distance, true
	}

	return best, found
}

// clean takes one robot through an update of its cleaning.
func (s *robotSystem) clean(robot *world.RobotComponent, routine *world.RoutineComponent, path *PathfindingComponent, position math.Vector, elapsedMs int64) {
	// A room that a breach has merged into another is gone
	if robot.Room != rooms.Outside {
		if _, ok := s.Rooms.Room(robot.Room); !ok {
			s.drop(robot, routine, path)
		}
	}

	switch {
	case robot.Room != rooms.Outside && robot.Sweeping:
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

// nearestRoom returns the room a robot goes to next, and the tile of it that it goes to.
func (s *robotSystem) nearestRoom(robot *world.RobotComponent, path *PathfindingComponent, position math.Vector) (rooms.ID, maps.Tile, bool) {
	var (
		best         rooms.ID
		bestTile     maps.Tile
		bestDistance float32
		found        bool
	)

	for _, room := range s.Rooms.Rooms() {
		if slices.Contains(robot.Cleaned, room.ID) || (path.CanEnter != nil && !path.CanEnter(room.ID)) {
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
