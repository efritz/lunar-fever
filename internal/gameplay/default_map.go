package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
)

// NpcSpawn is where an npc starts and how it deals with the bodies in its way.
type NpcSpawn struct {
	Position math.Vector
	Behavior NpcBehavior
}

// NewDefaultTileMap constructs the base used when no map has been saved from the editor. It
// has passages of every width an npc has to deal with, and more than one way between most
// pairs of rooms:
//
//	The hub (rows 4-9, cols 10-17), where the player starts, and the lab (rows 4-9,
//	cols 21-28) are joined by a two-tile passage. The gallery (rows 1-3, cols 12-24) runs
//	above both, with a door into each.
//
//	The store (rows 14-20, cols 8-15) is reached from the hub by a one-tile corridor with a
//	door at each end. The hangar (rows 14-20, cols 21-30) is reached from the lab by a
//	three-tile passage. Two one-tile corridors, each with a door, join the store and the
//	hangar.
//
// The columns to the left of the base are left empty for the rover.
func NewDefaultTileMap() *maps.TileMap {
	m := maps.NewTileMap(33, 23, maps.TileSize)

	floor := func(row1, col1, row2, col2 int) {
		for row := row1; row <= row2; row++ {
			for col := col1; col <= col2; col++ {
				commands.NewAddFloorMapCommand(m, row, col).Execute()
			}
		}
	}

	// A horizontal door sits on the bottom edge of a tile, and a vertical door on its right edge
	horizontalDoor := func(row, col int) {
		commands.NewAddHorizontalWallMapCommand(m, row, col).Execute()
		commands.NewAddHorizontalDoorMapCommand(m, row, col).Execute()
	}
	verticalDoor := func(row, col int) {
		commands.NewAddVerticalWallMapCommand(m, row, col).Execute()
		commands.NewAddVerticalDoorMapCommand(m, row, col).Execute()
	}

	floor(4, 10, 9, 17)   // hub
	floor(4, 21, 9, 28)   // lab
	floor(6, 18, 7, 20)   // two-tile passage from the hub to the lab
	floor(1, 12, 3, 24)   // gallery
	floor(14, 8, 20, 15)  // store
	floor(10, 11, 13, 11) // one-tile corridor from the hub to the store
	floor(14, 21, 20, 30) // hangar
	floor(10, 24, 13, 26) // three-tile passage from the lab to the hangar
	floor(16, 16, 16, 20) // upper one-tile corridor from the store to the hangar
	floor(19, 16, 19, 20) // lower one-tile corridor from the store to the hangar

	// Split the gallery from the hub and the lab, with a door into each
	for col := 12; col <= 17; col++ {
		commands.NewAddHorizontalWallMapCommand(m, 3, col).Execute()
	}
	for col := 21; col <= 24; col++ {
		commands.NewAddHorizontalWallMapCommand(m, 3, col).Execute()
	}
	horizontalDoor(3, 14)
	horizontalDoor(3, 23)

	// Doors at each end of the corridor from the hub to the store
	horizontalDoor(9, 11)
	horizontalDoor(13, 11)

	// One door on each of the corridors from the store to the hangar, both at the store end
	verticalDoor(16, 15)
	verticalDoor(19, 15)

	// Wall stubs to walk around
	for row := 7; row <= 9; row++ {
		commands.NewAddVerticalWallMapCommand(m, row, 14).Execute()
	}
	for row := 14; row <= 17; row++ {
		commands.NewAddVerticalWallMapCommand(m, row, 28).Execute()
	}

	return m
}

// DefaultNpcSpawns returns the npcs that populate the default map. Most of them step around
// other bodies, and of those most find another way when one blocks them. Each room has at
// least one that does not step around anything.
func DefaultNpcSpawns() []NpcSpawn {
	tile := func(row, col int) math.Vector {
		return math.Vector{X: float32(col*maps.TileSize + maps.TileSize/2), Y: float32(row*maps.TileSize + maps.TileSize/2)}
	}

	return []NpcSpawn{
		{Position: tile(5, 16), Behavior: NpcBehaviorReroute},  // hub
		{Position: tile(8, 16), Behavior: NpcBehaviorHold},     // hub
		{Position: tile(5, 23), Behavior: NpcBehaviorReroute},  // lab
		{Position: tile(6, 27), Behavior: NpcBehaviorWait},     // lab
		{Position: tile(8, 26), Behavior: NpcBehaviorShove},    // lab
		{Position: tile(2, 18), Behavior: NpcBehaviorWait},     // gallery
		{Position: tile(16, 10), Behavior: NpcBehaviorReroute}, // store
		{Position: tile(19, 13), Behavior: NpcBehaviorHold},    // store
		{Position: tile(16, 23), Behavior: NpcBehaviorReroute}, // hangar
		{Position: tile(19, 27), Behavior: NpcBehaviorShove},   // hangar
	}
}
