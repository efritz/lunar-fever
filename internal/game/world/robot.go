package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// RobotComponent is what a robot vacuum keeps of its cleaning and of its flight. A robot is in the
// npc group, so that the movement and routine systems walk it, and in no scientist group: it is not
// infected, entered, suffocated, or counted. It has health, which the rover takes, and one that has
// none is a wreck (World.Wrecked). What it does is the robot system's (npc.NewRobotSystem).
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
	// Room, which it gives up after Tuning.Robot.TravelGiveUpMs.
	TakenAtStart int64
	GoingMs      int64

	// WaitMs is how long a robot that found no room to go to waits before it looks again.
	WaitMs int64

	// Fleeing is true while the body the player controls is near enough and seen, and FleeingFrom
	// is that body. The routine of a fleeing robot is held and its order waits.
	Fleeing     bool
	FleeingFrom entity.Entity

	// FleeFurthest is the furthest a fleeing robot has got from the body it flees, and FleeStuckMs
	// how long it has fled since it last got further, which says it is cornered.
	FleeFurthest float32
	FleeStuckMs  int64

	// Cornered is true once a robot has been cornered, and until the body it fled is out of
	// Tuning.Robot.CalmReach or out of its sight: it does not flee that body again till then.
	Cornered bool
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

// Fleeing returns the body a robot flees, and false for one that is not fleeing, is a wreck, or is
// no robot.
func Fleeing(ctx *World, e entity.Entity) (entity.Entity, bool) {
	component, ok := ctx.RobotComponentManager.GetComponent(e)
	if !ok || !component.Fleeing || ctx.Fallen(e) {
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

// newRobotWreckBody returns the body of what is left of a robot that has been destroyed, where it
// was and turned as it was: an octagon of RobotApothem, as the robot was, named for a wreck, which
// lies where it is as a fallen scientist does.
func newRobotWreckBody(robot *physics.Body) *physics.Body {
	body := physics.NewBody(constants.BodyRobotWreck, []physics.Fixture{
		physics.NewOctagonFixture(
			0, 0, constants.RobotApothem, // bounds
			0.3, 0.2, // material
			0, 0, // friction
		),
	})
	body.Position = robot.Position
	body.SetOrient(robot.Orient)

	return body
}

// Wrecked returns true for a robot that has been destroyed: it has run out of health, and is a
// wreck that does nothing.
func (w *World) Wrecked(e entity.Entity) bool {
	return w.IsRobot(e) && w.Fallen(e)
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

// sweepDwellMs is how long a robot stands at a stop of its sweep: not at all, since a stop is
// only the end of a run of floor it cleans on its way.
const sweepDwellMs = 0

// Sweep returns the routine that cleans a room in a back-and-forth grid, from where a robot is: a
// stop at each end of each run of floor of the room. A run is the tiles of a row side by side that
// hold an item (no fixture covers them) with no wall between them, so that a robot cleans a run in a
// straight line and goes round what breaks one. The runs are taken one after another, each the one
// whose nearer end is nearest the end of the last (of two as near, the one of the lower row, and then
// column) and from that end, beginning with the end of a run of the top or the bottom row that is
// nearest the point, which is a corner of the room. In an open room that is the
// next row from the end the last finished at, so the rows alternate in direction; where a room has
// parts that are apart (a corridor that opens into it) one part is finished before the next. It
// returns false for a room with no such tile.
func Sweep(ctx *World, room rooms.ID, from math.Vector) (Routine, bool) {
	type run struct{ row, first, last int }

	var runs []run
	for row := 0; row < ctx.TileMap.Height(); row++ {
		open := false
		for col := 0; col < ctx.TileMap.Width(); col++ {
			if ctx.Rooms.At(row, col) != room || !ctx.TileMap.CanHoldItem(row, col) {
				open = false
				continue
			}

			if open && !ctx.TileMap.HasBarrier(row, col, maps.WestSide) && ctx.TileMap.CanStep(row, col, maps.WestSide) {
				runs[len(runs)-1].last = col
				continue
			}

			runs = append(runs, run{row: row, first: col, last: col})
			open = true
		}
	}

	if len(runs) == 0 {
		return Routine{}, false
	}

	stop := func(row, col int) Step {
		return Step{Stop: Stop{Name: "sweep", Tile: maps.Tile{Row: row, Col: col}, DwellMs: sweepDwellMs}}
	}

	// The first run is of the top or the bottom row, so that a robot begins in a corner
	top, bottom := runs[0].row, runs[len(runs)-1].row

	routine := Routine{}
	at := from
	for len(runs) > 0 {
		// The runs are in the order of their rows and columns, so the first of two as near is kept
		best, fromFirst, bestDistance := 0, true, float32(-1)
		for i, r := range runs {
			if len(routine.Steps) == 0 && r.row != top && r.row != bottom {
				continue
			}

			for _, end := range []struct {
				col   int
				first bool
			}{{r.first, true}, {r.last, false}} {
				if distance := maps.TileCenter(r.row, end.col).Sub(at).Len(); bestDistance < 0 || distance < bestDistance {
					best, fromFirst, bestDistance = i, end.first, distance
				}
			}
		}

		r := runs[best]
		runs = slices.Delete(runs, best, best+1)

		begin, end := r.first, r.last
		if !fromFirst {
			begin, end = end, begin
		}

		routine.Steps = append(routine.Steps, stop(r.row, begin))
		if end != begin {
			routine.Steps = append(routine.Steps, stop(r.row, end))
		}

		at = maps.TileCenter(r.row, end)
	}

	return routine, true
}

// NearestTile returns the tile of a room nearest a point that holds an item, which is where a
// robot goes to get into the room, and false for a room with none.
func NearestTile(ctx *World, room rooms.ID, from math.Vector) (maps.Tile, float32, bool) {
	var best maps.Tile
	bestDistance, found := float32(0), false

	for row := 0; row < ctx.TileMap.Height(); row++ {
		for col := 0; col < ctx.TileMap.Width(); col++ {
			if ctx.Rooms.At(row, col) != room || !ctx.TileMap.CanHoldItem(row, col) {
				continue
			}

			if distance := maps.TileCenter(row, col).Sub(from).Len(); !found || distance < bestDistance {
				best, bestDistance, found = maps.Tile{Row: row, Col: col}, distance, true
			}
		}
	}

	return best, bestDistance, found
}
