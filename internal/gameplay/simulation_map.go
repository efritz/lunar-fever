package gameplay

import (
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
)

// NewSimulationTestMap constructs a small base exercising the awkward cases for npc movement:
//
//	Room A (rows 1-5, cols 1-5) with a wall stub, joined by a door to
//	Room B (rows 1-5, cols 6-10). A straight one-tile corridor leads from a door in
//	Room B down to Room C (rows 9-12, cols 3-10), and a one-tile corridor with a bend
//	leads from a door in Room A down to Room C. Room C has a wall stub of its own.
//	A sealed closet (rows 11-12, col 1) is disconnected from the rest of the base.
func NewSimulationTestMap() *maps.TileMap {
	m := maps.NewTileMap(12, 14, maps.TileSize)

	floor := func(row1, col1, row2, col2 int) {
		for row := row1; row <= row2; row++ {
			for col := col1; col <= col2; col++ {
				commands.NewAddFloorMapCommand(m, row, col).Execute()
			}
		}
	}

	floor(1, 1, 5, 10)  // rooms A and B
	floor(9, 3, 12, 10) // room C
	floor(6, 8, 8, 8)   // straight corridor from B to C
	floor(6, 2, 8, 2)   // corridor from A ...
	floor(8, 3, 8, 3)   // ... bending into C
	floor(11, 1, 12, 1) // sealed closet, unreachable from everywhere else

	// Split rooms A and B, joined by a door
	for row := 1; row <= 5; row++ {
		commands.NewAddVerticalWallMapCommand(m, row, 5).Execute()
	}
	commands.NewAddVerticalDoorMapCommand(m, 3, 5).Execute()

	// Doors from rooms A and B into their corridors
	for _, col := range []int{2, 8} {
		commands.NewAddHorizontalWallMapCommand(m, 5, col).Execute()
		commands.NewAddHorizontalDoorMapCommand(m, 5, col).Execute()
	}

	// Wall stubs to walk around
	for col := 1; col <= 3; col++ {
		commands.NewAddHorizontalWallMapCommand(m, 2, col).Execute()
	}
	for row := 9; row <= 10; row++ {
		commands.NewAddVerticalWallMapCommand(m, row, 6).Execute()
	}

	return m
}
