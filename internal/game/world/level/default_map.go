package level

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Where the player and the rover start on the default map: the player in the hub, and the
// rover in the hangar, parked in the bay between the passage from the lab and the wall stub.
// The player has to be able to walk to the rover to get in it.
var (
	defaultPlayerSpawn = math.Vector{X: 824, Y: 400}
	defaultRoverSpawn  = math.Vector{X: 1738, Y: 1028}

	// defaultPatientSpawn is where the infected npc stands, on the floor of the hub a few
	// steps from the player, so that the switch can be tried at once.
	defaultPatientSpawn = maps.TileCenter(7, 13)
)

// Default returns the level played when no map has been saved from the editor: the
// default map and everyone on it.
func Default() Level {
	return Level{
		TileMap: NewDefaultTileMap(),
		Player:  defaultPlayerSpawn,
		Rovers:  []math.Vector{defaultRoverSpawn},
		Npcs:    append(DefaultNpcSpawns(), npc.Spawn{Position: defaultPatientSpawn, Infected: true}),
		Objects: defaultObjectSpawns(),
	}
}

// NewDefaultTileMap constructs the base of the default level. It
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
// The rover is parked in the hangar, and the three-tile passage is wide enough to drive it
// out into the lab.
func NewDefaultTileMap() *maps.TileMap {
	m := maps.NewTileMap(33, 23)

	floor := func(row1, col1, row2, col2 int) {
		for row := row1; row <= row2; row++ {
			for col := col1; col <= col2; col++ {
				m.AddFloor(row, col)
			}
		}
	}

	// A horizontal door sits on the bottom edge of a tile, and a vertical door on its right edge
	horizontalDoor := func(row, col int) {
		m.SetEdge(row, col, maps.SouthEdge, maps.EdgeDoor)
	}
	verticalDoor := func(row, col int) {
		m.SetEdge(row, col, maps.EastEdge, maps.EdgeDoor)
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
		m.SetEdge(3, col, maps.SouthEdge, maps.EdgeWall)
	}
	for col := 21; col <= 24; col++ {
		m.SetEdge(3, col, maps.SouthEdge, maps.EdgeWall)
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
		m.SetEdge(row, 14, maps.EastEdge, maps.EdgeWall)
	}
	for row := 14; row <= 17; row++ {
		m.SetEdge(row, 28, maps.EastEdge, maps.EdgeWall)
	}

	furnish(m)

	return m
}

// furnish puts the fixtures in the rooms of the default map. Each room has some, against its
// walls and clear of what has to be reached: the doors and the openings into the passages, the
// places where the npcs, the charges, and the beacon start, and where the player and the rover
// start, so that no one is born inside one and every room can still be crossed.
func furnish(m *maps.TileMap) {
	place := func(kind maps.FixtureBit, row, col int) {
		m.PlaceFixture(row, col, maps.Fixtures[kind])
	}

	// The hub: a table with a chair at it, and a bench by the passage to the lab
	place(maps.FixtureTable, 6, 11)
	place(maps.FixtureChair, 6, 10)
	place(maps.FixtureBench, 8, 17)

	// The lab: consoles along its north wall, on either side of the door from the gallery,
	// and lockers along the west wall below the passage from the hub
	place(maps.FixtureConsole, 4, 21)
	place(maps.FixtureConsole, 4, 22)
	place(maps.FixtureConsole, 4, 26)
	place(maps.FixtureConsole, 4, 27)
	place(maps.FixtureLocker, 8, 21)
	place(maps.FixtureLocker, 9, 21)

	// The gallery: a console at each end of its north wall
	place(maps.FixtureConsole, 1, 15)
	place(maps.FixtureConsole, 1, 21)

	// The store: crates in the north west corner and along the south wall, and lockers down
	// the west wall
	place(maps.FixtureCrate, 14, 8)
	place(maps.FixtureCrate, 14, 9)
	place(maps.FixtureCrate, 15, 8)
	place(maps.FixtureCrate, 20, 13)
	place(maps.FixtureCrate, 20, 14)
	place(maps.FixtureLocker, 17, 8)
	place(maps.FixtureLocker, 18, 8)
	place(maps.FixtureLocker, 19, 8)

	// The hangar: crates along its south wall, away from the rover, and lockers beside the
	// corridors from the store
	place(maps.FixtureCrate, 20, 22)
	place(maps.FixtureCrate, 20, 23)
	place(maps.FixtureCrate, 20, 26)
	place(maps.FixtureCrate, 14, 30)
	place(maps.FixtureCrate, 15, 30)
	place(maps.FixtureLocker, 17, 21)
	place(maps.FixtureLocker, 18, 21)
}

// DefaultNpcSpawns returns the npcs that populate the default map. Most of them step around
// other bodies, and of those most find another way when one blocks them. Each room has at
// least one that does not step around anything. Three of them have a charge on them, which
// is had by looting them once they are dead.
func DefaultNpcSpawns() []npc.Spawn {
	return []npc.Spawn{
		{Position: maps.TileCenter(5, 16), Behavior: npc.BehaviorReroute},                                                 // hub
		{Position: maps.TileCenter(8, 16), Behavior: npc.BehaviorHold, Carries: []world.ObjectKind{world.ObjectCharge}},   // hub
		{Position: maps.TileCenter(5, 23), Behavior: npc.BehaviorReroute},                                                 // lab
		{Position: maps.TileCenter(6, 27), Behavior: npc.BehaviorWait, Carries: []world.ObjectKind{world.ObjectCharge}},   // lab
		{Position: maps.TileCenter(8, 26), Behavior: npc.BehaviorShove},                                                   // lab
		{Position: maps.TileCenter(2, 18), Behavior: npc.BehaviorWait},                                                    // gallery
		{Position: maps.TileCenter(16, 10), Behavior: npc.BehaviorReroute},                                                // store
		{Position: maps.TileCenter(19, 13), Behavior: npc.BehaviorHold},                                                   // store
		{Position: maps.TileCenter(16, 23), Behavior: npc.BehaviorReroute},                                                // hangar
		{Position: maps.TileCenter(19, 27), Behavior: npc.BehaviorShove, Carries: []world.ObjectKind{world.ObjectCharge}}, // hangar
	}
}

// defaultObjectSpawns returns the objects that the default level starts with: a charge
// across the room from the player, and one in a corner of the room above, of the room
// below, and of the hangar, and a beacon in the west end of the gallery, which hums where
// the player can hear it from the hub. Each lies clear of the doors and of where the npcs
// start.
func defaultObjectSpawns() []ObjectSpawn {
	return []ObjectSpawn{
		{Kind: world.ObjectCharge, Position: math.Vector{X: 672, Y: 288}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 1568, Y: 96}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 544, Y: 1312}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 1952, Y: 1312}},
		{Kind: world.ObjectBeacon, Position: maps.TileCenter(2, 12)},
	}
}
