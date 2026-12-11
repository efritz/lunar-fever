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
	// Room, which it gives up after Tuning.Robot.TravelGiveUpMs.
	TakenAtStart int64
	GoingMs      int64

	// WaitMs is how long a robot that found no room to go to waits before it looks again.
	WaitMs int64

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

// sweepDwellMs is how long a robot stands at a stop of its sweep: not at all, since a stop is
// only the end of a run of floor it cleans on its way.
const sweepDwellMs = 0

// Sweep returns the routine that cleans a room in a back-and-forth grid, from the corner of the
// room nearest a point: a stop at each end of each run of floor of each row of the room, the
// rows taken from the nearer of its top and bottom, alternating in direction. A run is the tiles
// of a row side by side that hold an item (no fixture covers them) with no wall between them,
// so that a robot cleans a run in a straight line and goes round what breaks one. It returns
// false for a room with no such tile.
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

	// From the nearer of the top and the bottom, and along the first row from its nearer end
	start := maps.TileAt(from)
	downward := start.Row-runs[0].row <= runs[len(runs)-1].row-start.Row
	if !downward {
		slices.Reverse(runs)
	}

	firstRow := runs[0].row
	rightward := true
	for _, r := range runs {
		if r.row != firstRow {
			break
		}
		if absInt(start.Col-r.first) > absInt(start.Col-r.last) {
			rightward = false
		}
	}

	routine := Routine{}
	for i := 0; i < len(runs); {
		// The runs of one row, in the direction of the row
		j := i
		for j < len(runs) && runs[j].row == runs[i].row {
			j++
		}

		row := slices.Clone(runs[i:j])
		slices.SortFunc(row, func(a, b run) int { return a.first - b.first })
		if !rightward {
			slices.Reverse(row)
		}

		for _, r := range row {
			first, last := r.first, r.last
			if !rightward {
				first, last = last, first
			}

			routine.Steps = append(routine.Steps, Step{Stop: Stop{Name: "sweep", Tile: maps.Tile{Row: r.row, Col: first}, DwellMs: sweepDwellMs}})
			if last != first {
				routine.Steps = append(routine.Steps, Step{Stop: Stop{Name: "sweep", Tile: maps.Tile{Row: r.row, Col: last}, DwellMs: sweepDwellMs}})
			}
		}

		rightward = !rightward
		i = j
	}

	return routine, true
}

// absInt returns the size of a whole number.
func absInt(n int) int {
	if n < 0 {
		return -n
	}

	return n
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
