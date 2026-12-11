package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// RobotComponent is what a robot vacuum keeps of its cleaning and of its flight. A robot is in the
// npc group, so that the movement and routine systems walk it, and in no scientist group: it is not
// infected, entered, hurt, or counted. What it does is the robot system's (npc.NewRobotSystem).
type RobotComponent struct {
	// Room is the room the robot is sweeping, or on its way to, and Sweeping is true once it is
	// in it and its sweep is the routine it keeps (RoutineComponent.Own). A room of no id is none.
	Room     rooms.ID
	Sweeping bool

	// Cleaned are the rooms swept in this round, in the order they were swept. A round ends when
	// no room that the robot may go to is left out of it, and the next begins with none.
	Cleaned []rooms.ID

	// TakenAtStart is how many steps the routine component had taken (RoutineComponent.Taken)
	// when the routine the robot keeps was given, so that the end of a sweep is when it has
	// taken as many more as the sweep has steps. GoingMs is how long it has been on its way to
	// Room, which it gives up after Tuning.Robot.GiveUpMs.
	TakenAtStart int64
	GoingMs      int64

	// Fleeing is true while an infected body is near enough and seen, and FleeingFrom is the
	// nearest such body. The routine of a fleeing robot is held and its order waits.
	Fleeing     bool
	FleeingFrom entity.Entity
}

type RobotComponentType struct{}

var robotComponentType = RobotComponentType{}

func (c *RobotComponent) ComponentType() RobotComponentType {
	return robotComponentType
}

// IsRobot returns true for a robot vacuum.
func (w *World) IsRobot(e entity.Entity) bool {
	return w.GroupManager.HasGroup(e, constants.KindRobot)
}

// Fleeing returns the body a robot flees, and false for one that is not fleeing or is no robot.
func Fleeing(ctx *World, e entity.Entity) (entity.Entity, bool) {
	component, ok := ctx.RobotComponentManager.GetComponent(e)
	if !ok || !component.Fleeing {
		return entity.Entity{}, false
	}

	return component.FleeingFrom, true
}

// NewRobotBody returns the body of a robot vacuum: an octagon of RobotApothem, smaller than a
// scientist, so that it fits wherever the mesh, which is inset for a scientist, lets it go.
func NewRobotBody() *physics.Body {
	return physics.NewBody(constants.KindRobot, []physics.Fixture{
		physics.NewOctagonFixture(
			0, 0, constants.RobotApothem, // bounds
			0.3, 0.2, // material
			0, 0, // friction
		),
	})
}

// IsAirLockRoom returns true if a room is the chamber of an air lock.
func (w *World) IsAirLockRoom(room rooms.ID) bool {
	for _, lock := range w.airLocks {
		if lock.Room == room {
			return true
		}
	}

	return false
}
