package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// RobotComponent is what a robot vacuum keeps of its cleaning and of its flight. A robot is in the
// npc group, so that the movement and routine systems walk it, and in no scientist group: it is not
// infected, entered, suffocated, or counted. It has health, which the rover and a blast take, and
// one that has none is a wreck (World.Wrecked). What it does is the robot system's
// (npc.NewRobotSystem).
type RobotComponent struct {
	// Room is the room the robot is sweeping, or on its way to, and Sweeping is true once it is
	// in it and its sweep is the routine it keeps (RoutineComponent.Own). A room of no id is none.
	Room     rooms.ID
	Sweeping bool

	// Section is the rooms the robot cleans, and no others, in the order of their ids: its part of
	// the base (DivideSections), which the robot system decides once there are robots, and Sectioned
	// says it has. A room a breach merges away is gone from it, and its tiles are the section of the
	// robot whose room they joined.
	Section   []rooms.ID
	Sectioned bool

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
// only the end of a straight stretch of floor it cleans on its way.
const sweepDwellMs = 0

// Sweep returns the routine that cleans a room as one snake over its tiles, from where a robot is:
// down the first lane, over to the next, back up it, and so on, every tile of the room that holds an
// item (no fixture covers it) in that order. The lanes are the columns of a room at least as wide
// as it is tall, and the rows of one taller than it is wide, so that the snake steps along the long
// side of the room. It begins at the corner of the room's bounds nearest the point (of two as near,
// the first of top left, top right, bottom left, bottom right), and the lanes are taken from that
// side, each the other way from the last that had a tile.
//
// A stop is put at each end of each straight stretch of a lane: the tiles of the lane side by side
// with no wall between them. A tile that does not hold an item, or a wall across the lane, ends a
// stretch, and the snake goes on with the next tile of the lane that does, which the routine's walk
// takes the robot round to; so the robot does not slow at each tile, and goes round only what is in
// its way. It returns false for a room with no such tile.
func Sweep(ctx *World, room rooms.ID, from math.Vector) (Routine, bool) {
	in := func(row, col int) bool {
		return ctx.Rooms.At(row, col) == room && ctx.TileMap.CanHoldItem(row, col)
	}

	// The bounds of the tiles of the room
	minRow, maxRow, minCol, maxCol, found := 0, 0, 0, 0, false
	for row := 0; row < ctx.TileMap.Height(); row++ {
		for col := 0; col < ctx.TileMap.Width(); col++ {
			if !in(row, col) {
				continue
			}

			if !found {
				minRow, maxRow, minCol, maxCol, found = row, row, col, col, true
				continue
			}

			minRow, maxRow = min(minRow, row), max(maxRow, row)
			minCol, maxCol = min(minCol, col), max(maxCol, col)
		}
	}

	if !found {
		return Routine{}, false
	}

	// The corner nearest the point, and which way the lanes and the tiles of a lane go from it
	startRow, startCol, bestDistance := minRow, minCol, float32(-1)
	for _, corner := range [...]maps.Tile{{Row: minRow, Col: minCol}, {Row: minRow, Col: maxCol}, {Row: maxRow, Col: minCol}, {Row: maxRow, Col: maxCol}} {
		if distance := maps.TileCenter(corner.Row, corner.Col).Sub(from).Len(); bestDistance < 0 || distance < bestDistance {
			startRow, startCol, bestDistance = corner.Row, corner.Col, distance
		}
	}

	rowStep, colStep := 1, 1
	if startRow == maxRow {
		rowStep = -1
	}
	if startCol == maxCol {
		colStep = -1
	}

	// A lane is a column or a row, and along is the way through it; across is from lane to lane
	byColumns := maxCol-minCol >= maxRow-minRow
	lanes, length := maxCol-minCol+1, maxRow-minRow+1
	laneStep, alongStep, alongSide := colStep, rowStep, maps.SouthSide
	if !byColumns {
		lanes, length = length, lanes
		laneStep, alongStep, alongSide = rowStep, colStep, maps.EastSide
	}
	if alongStep < 0 {
		alongSide = maps.NorthSide
		if !byColumns {
			alongSide = maps.WestSide
		}
	}

	// tile returns the row and column of a place along a lane
	tile := func(lane, along int) (int, int) {
		if byColumns {
			return startRow + along*alongStep, startCol + lane*laneStep
		}

		return startRow + lane*laneStep, startCol + along*alongStep
	}

	stop := func(row, col int) Step {
		return Step{Stop: Stop{Name: "sweep", Tile: maps.Tile{Row: row, Col: col}, DwellMs: sweepDwellMs}}
	}

	routine := Routine{}
	forward := true
	for lane := range lanes {
		had := false
		var first, last maps.Tile
		open := false

		flush := func() {
			if !open {
				return
			}

			routine.Steps = append(routine.Steps, stop(first.Row, first.Col))
			if last != first {
				routine.Steps = append(routine.Steps, stop(last.Row, last.Col))
			}
			open = false
		}

		for i := range length {
			along := i
			if !forward {
				along = length - 1 - i
			}

			row, col := tile(lane, along)
			if !in(row, col) {
				flush()
				continue
			}

			// The side of the last tile toward this one, the way the lane is walked now
			side := alongSide
			if !forward {
				side = opposite(alongSide)
			}
			if open && joined(ctx, last, side) {
				last = maps.Tile{Row: row, Col: col}
				continue
			}

			flush()
			first, last, open, had = maps.Tile{Row: row, Col: col}, maps.Tile{Row: row, Col: col}, true, true
		}

		flush()
		if had {
			forward = !forward
		}
	}

	return routine, true
}

// joined returns true if a body walks straight on from a tile to its neighbor on a side: no wall,
// door, or wall of a fixture stands between them.
func joined(ctx *World, from maps.Tile, side maps.TileSide) bool {
	return !ctx.TileMap.HasBarrier(from.Row, from.Col, side) && ctx.TileMap.CanStep(from.Row, from.Col, side)
}

// opposite returns the side of a tile across from a side.
func opposite(side maps.TileSide) maps.TileSide {
	switch side {
	case maps.NorthSide:
		return maps.SouthSide
	case maps.SouthSide:
		return maps.NorthSide
	case maps.WestSide:
		return maps.EastSide
	default:
		return maps.WestSide
	}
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
