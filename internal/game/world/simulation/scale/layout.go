package scale

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// roomCols and roomRows are the size of a room in tiles. A room is big enough to hold a
	// crowd and to cross, and small enough that a base of a few hundred has a few thousand
	// tiles.
	roomCols = 8
	roomRows = 6

	// margin is the tiles of empty map around the base, so that nothing is at the edge of it.
	margin = 1

	// stubLength is how many tiles long the wall that stands in each room is. It leaves the
	// room something to walk around.
	stubLength = 3
)

// Layout is a base made only of a number of rooms.
type Layout struct {
	// TileMap is the base. Nothing has been built from it.
	TileMap *maps.TileMap

	// Rooms is how many rooms there are, and Floors is the center of each tile of floor, in
	// order of row and then column: where an npc may be sent.
	Rooms  int
	Floors []math.Vector
}

// NewLayout returns a base of the given number of rooms. They are laid out in a grid as
// square as the number allows, the last row partly empty. Each is joined to the rooms beside
// and below it by a wall across the whole of the shared side with a door of one tile in it,
// so every walk from one room to another passes through doors, and the base is one piece.
// Each room has a short wall standing inside it.
func NewLayout(rooms int) (Layout, error) {
	if rooms < 1 {
		return Layout{}, fmt.Errorf("a base has at least one room, not %d", rooms)
	}

	cols := 1
	for cols*cols < rooms {
		cols++
	}
	gridRows := (rooms + cols - 1) / cols

	tileMap := maps.NewTileMap(2*margin+cols*roomCols, 2*margin+gridRows*roomRows)

	// A room is the index at (i, j) in row i of the grid and column j.
	exists := func(i, j int) bool { return i >= 0 && j >= 0 && j < cols && i*cols+j < rooms }

	for i := range gridRows {
		for j := range cols {
			if !exists(i, j) {
				continue
			}

			for row := range roomRows {
				for col := range roomCols {
					tileMap.AddFloor(margin+i*roomRows+row, margin+j*roomCols+col)
				}
			}
		}
	}

	for i := range gridRows {
		for j := range cols {
			if !exists(i, j) {
				continue
			}

			top, left := margin+i*roomRows, margin+j*roomCols

			// The room's wall to the east and south, each with a door where the two sides
			// are at their middles.
			if exists(i, j+1) {
				for row := top; row < top+roomRows; row++ {
					tileMap.SetEdge(row, left+roomCols-1, maps.EastEdge, maps.EdgeWall)
				}
				tileMap.SetEdge(top+roomRows/2, left+roomCols-1, maps.EastEdge, maps.EdgeDoor)
			}
			if exists(i+1, j) {
				for col := left; col < left+roomCols; col++ {
					tileMap.SetEdge(top+roomRows-1, col, maps.SouthEdge, maps.EdgeWall)
				}
				tileMap.SetEdge(top+roomRows-1, left+roomCols/2, maps.SouthEdge, maps.EdgeDoor)
			}

			// A wall to walk around, off the middle of the room so that it is not in line
			// with the doors.
			for col := left + 1; col < left+1+stubLength; col++ {
				tileMap.SetEdge(top+1, col, maps.SouthEdge, maps.EdgeWall)
			}
		}
	}

	var floors []math.Vector
	for row := range tileMap.Height() {
		for col := range tileMap.Width() {
			if tileMap.GetBit(row, col, maps.FloorBit) {
				floors = append(floors, maps.TileCenter(row, col))
			}
		}
	}

	return Layout{TileMap: tileMap, Rooms: rooms, Floors: floors}, nil
}
