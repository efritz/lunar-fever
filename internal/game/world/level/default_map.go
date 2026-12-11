package level

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// Where the player starts on the default map, in the hub of the old core of the base, and
// the infected npc beside them, so that the switch can be tried at once.
var (
	defaultPlayerSpawn  = math.Vector{X: 824, Y: 400}
	defaultPatientSpawn = maps.TileCenter(7, 13)
)

// The garage is the north of the surface: four bays side by side (rows 40-44), each 13 tiles
// wide and open on its north to the walk along the foot of the air locks (row 39). A rover is 3.4
// tiles across and 3.8 long, so one parked on the middle of its bay has more than four tiles
// to either side, and 0.6 of a tile to the wall at its tail. The wall at the south of the bays
// has a rover door of five doors in the middle of each, and the apron beyond it (rows 45-47)
// is open on its south to the regolith. Each bay is one of defaultBayCols, the column of the
// middle of its door.
var defaultBayCols = []int{12, 25, 38, 51}

const (
	// defaultBayRow is the row the rovers are parked on, and defaultBayDoorRow the last row of a
	// bay, whose south edge has the doors.
	defaultBayRow     = 42
	defaultBayDoorRow = 44
)

// defaultRoverSpawns are where the rovers are parked, one in the middle of each bay.
var defaultRoverSpawns = []math.Vector{
	maps.TileCenter(defaultBayRow, defaultBayCols[0]),
	maps.TileCenter(defaultBayRow, defaultBayCols[1]),
	maps.TileCenter(defaultBayRow, defaultBayCols[2]),
	maps.TileCenter(defaultBayRow, defaultBayCols[3]),
}

// defaultRoverDoors are the tiles that mark the rover doors, one on the floor of each bay beside
// the middle door of its doorway.
var defaultRoverDoors = []maps.Tile{
	{Row: defaultBayDoorRow, Col: defaultBayCols[0]},
	{Row: defaultBayDoorRow, Col: defaultBayCols[1]},
	{Row: defaultBayDoorRow, Col: defaultBayCols[2]},
	{Row: defaultBayDoorRow, Col: defaultBayCols[3]},
}

// defaultSwitches are the switches of the rover doors, two for each: one inside the bay and one
// on the apron, each on the tile at the west end of the doors. A driver reaches a switch from
// 72 units of the rover, and a rover is 3.8 tiles long, so the one inside is reached from the
// seat of the parked rover and the one outside from where it stops once it is clear of the
// doors. Each is within a tile or two of its own doorway's middle, and 13 tiles from the next.
var defaultSwitches = []maps.Tile{
	{Row: defaultBayDoorRow, Col: defaultBayCols[0] - 2},
	{Row: defaultBayDoorRow + 1, Col: defaultBayCols[0] - 2},
	{Row: defaultBayDoorRow, Col: defaultBayCols[1] - 2},
	{Row: defaultBayDoorRow + 1, Col: defaultBayCols[1] - 2},
	{Row: defaultBayDoorRow, Col: defaultBayCols[2] - 2},
	{Row: defaultBayDoorRow + 1, Col: defaultBayCols[2] - 2},
	{Row: defaultBayDoorRow, Col: defaultBayCols[3] - 2},
	{Row: defaultBayDoorRow + 1, Col: defaultBayCols[3] - 2},
}

// defaultAirLocks are the tiles in the middle of the chambers of the four air locks that lead
// from the south of the base onto the surface.
var defaultAirLocks = []maps.Tile{
	{Row: 37, Col: 13}, // workshop
	{Row: 37, Col: 26}, // surgery
	{Row: 37, Col: 36}, // greenhouse
	{Row: 37, Col: 53}, // battery bay
}

// defaultVents are the ends of the vents of the default map, joined in pairs in the order they
// are listed, each pair between two rooms of two sectors.
var defaultVents = [][2]maps.Tile{
	{{Row: 2, Col: 13}, {Row: 3, Col: 35}},   // gallery to mess hall
	{{Row: 16, Col: 9}, {Row: 29, Col: 9}},   // store to workshop
	{{Row: 6, Col: 50}, {Row: 14, Col: 52}},  // wardroom to the last cabin
	{{Row: 33, Col: 20}, {Row: 32, Col: 32}}, // ward to greenhouse
	{{Row: 29, Col: 40}, {Row: 32, Col: 46}}, // greenhouse to reactor
	{{Row: 18, Col: 29}, {Row: 25, Col: 40}}, // hangar to concourse
}

// defaultLockers and defaultTerminals are where the receiving locker and the terminal stand: the
// locker on the floor of the concourse in front of its north wall, where the lockers of the
// base are, and the terminal in the lab in front of its consoles. Each is clear of the doors
// and of where anyone starts, and stands in the open so that the passages are as wide as they
// were.
var (
	defaultLockers   = []maps.Tile{{Row: 25, Col: 41}}
	defaultTerminals = []maps.Tile{{Row: 5, Col: 22}}
)

// defaultAlarms are where the alarms of the base stand: one in the hub, one in the mess hall, and one
// in the concourse west of the receiving locker, so that a wary npc of any sector has one near. Each
// is clear of the doors and stands in the open.
var defaultAlarms = []maps.Tile{{Row: 9, Col: 11}, {Row: 8, Col: 38}, {Row: 25, Col: 36}}

// defaultRobots are where the two robot vacuums start: one in the hub, in a corner away from the
// player, and one in the mess hall.
var defaultRobots = []maps.Tile{{Row: 4, Col: 17}, {Row: 2, Col: 42}}

// defaultStocked is what the receiving locker starts with: a sample case, for the freight handlers
// to carry.
var defaultStocked = []Stocking{{Tile: defaultLockers[0], Kind: world.ObjectCase}}

// defaultHangarStop is the tile in the hangar where a freight handler leaves a case, clear of the
// doors and of where anyone starts. The rover bays are on the surface, where a body with no suit has
// no air, so the handler's other place is the hangar that the rovers are brought in to.
var defaultHangarStop = maps.Tile{Row: 17, Col: 25}

// defaultRoutines are the routines of the roles of the default map: the freight handler takes the
// sample case out of the receiving locker in the concourse, takes it to the hangar, and puts it back
// in the locker, and again.
func defaultRoutines() []world.Routine {
	locker := defaultLockers[0]
	task := func(action world.Action) *world.Task {
		return &world.Task{Thing: world.InteractableLocker, Action: action, Kind: world.ObjectCase, ByKind: true}
	}

	return []world.Routine{{Role: world.RoleFreightHandler, Steps: []world.Step{
		{Stop: world.Stop{Name: "stores (take out)", Tile: locker, DwellMs: 2000, Task: task(world.ActionRetrieve)}},
		{Stop: world.Stop{Name: "the hangar", Tile: defaultHangarStop, DwellMs: 6000}},
		{Stop: world.Stop{Name: "stores (put in)", Tile: locker, DwellMs: 2000, Task: task(world.ActionStow)}},
	}}}
}

// defaultRacks are where the racks of suits stand: one on the side of the base of each air lock,
// three rows north and two columns west of its tile, clear of the doors and of where anyone
// starts. Each starts with a suit.
var defaultRacks = func() []maps.Tile {
	racks := make([]maps.Tile, 0, len(defaultAirLocks))
	for _, lock := range defaultAirLocks {
		racks = append(racks, maps.Tile{Row: lock.Row - 3, Col: lock.Col - 2})
	}

	return racks
}()

// defaultOutdoors are a tile of the garage and a tile of the apron, the two rooms of the
// surface, each of which starts with no air.
var defaultOutdoors = []maps.Tile{{Row: 43, Col: 30}, {Row: 46, Col: 30}}

// Default returns the level played when no map has been saved from the editor: the
// default map and everyone on it.
func Default() Level {
	return Level{
		TileMap:  NewDefaultTileMap(),
		Player:   defaultPlayerSpawn,
		Rovers:   slices.Clone(defaultRoverSpawns),
		Npcs:     append(DefaultNpcSpawns(), npc.Spawn{Position: defaultPatientSpawn, Infected: true}),
		Objects:  defaultObjectSpawns(),
		Robots:   defaultRobotSpawns(),
		AirLocks: slices.Clone(defaultAirLocks),
		Vents:    slices.Clone(defaultVents),
		Outdoors: slices.Clone(defaultOutdoors),

		RoverDoors: slices.Clone(defaultRoverDoors),
		Switches:   slices.Clone(defaultSwitches),

		Lockers:   slices.Clone(defaultLockers),
		Stocked:   slices.Clone(defaultStocked),
		Routines:  defaultRoutines(),
		Racks:     slices.Clone(defaultRacks),
		Terminals: slices.Clone(defaultTerminals),
		Alarms:    slices.Clone(defaultAlarms),
	}
}

// builder draws the default map. A room is floor, and floor that touches floor is open to it
// until a wall or a door is drawn between them, so each part of the base is drawn as floor
// first, then the walls that divide it, then the doors.
type builder struct {
	m *maps.TileMap
}

func (b builder) floor(row1, col1, row2, col2 int) {
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			b.m.AddFloor(row, col)
		}
	}
}

// horizontalDoor puts a door on the bottom edge of a tile, and verticalDoor one on its right.
func (b builder) horizontalDoor(row, col int) {
	b.m.SetEdge(row, col, maps.SouthEdge, maps.EdgeDoor)
}

func (b builder) verticalDoor(row, col int) {
	b.m.SetEdge(row, col, maps.EastEdge, maps.EdgeDoor)
}

// wallBelow puts a wall on the bottom edge of each tile of a row from col1 to col2 that has
// floor below it, to divide two rooms that were drawn side by side.
func (b builder) wallBelow(row, col1, col2 int) {
	for col := col1; col <= col2; col++ {
		if b.m.GetBit(row, col, maps.FloorBit) && b.m.GetBit(row+1, col, maps.FloorBit) {
			b.m.SetEdge(row, col, maps.SouthEdge, maps.EdgeWall)
		}
	}
}

// wallRightOf is wallBelow for the right edge of each tile of a column from row1 to row2.
func (b builder) wallRightOf(col, row1, row2 int) {
	for row := row1; row <= row2; row++ {
		if b.m.GetBit(row, col, maps.FloorBit) && b.m.GetBit(row, col+1, maps.FloorBit) {
			b.m.SetEdge(row, col, maps.EastEdge, maps.EdgeWall)
		}
	}
}

func (b builder) place(kind maps.FixtureBit, row, col int) {
	b.m.PlaceFixture(row, col, maps.Fixtures[kind])
}

// NewDefaultTileMap constructs the base of the default level: five sectors and the surface they
// open onto, 62 tiles by 56.
//
// The old core is the operations sector. The hub (rows 4-9, cols 10-17) and the lab (rows 4-9,
// cols 21-28) are joined by a two-tile passage, and the gallery (rows 1-3, cols 12-24) runs above
// both with a door into each. The store (rows 14-20, cols 8-15) is reached from the hub by a
// one-tile corridor with a door at each end, and the hangar (rows 14-20, cols 21-30) from the lab
// by a three-tile passage. Two one-tile corridors, each with a door, join the store and the
// hangar. This has passages of every width an npc has to deal with, and more than one way
// between most pairs of rooms.
//
// The habitat (rows 1-16, cols 34-54) is east of it: a mess hall and a wardroom side by side,
// and below them a corridor with a door into each of five cabins. A corridor from the lab and one
// from the gallery lead to the mess hall, and a corridor down the east side from the crew corridor
// to the concourse.
//
// The concourse (rows 24-27, cols 8-56) is a hall along the whole of the south. The store and the
// hangar open onto it through corridors, and the habitat through the east corridor. Along its
// south are the workshop (rows 28-35, cols 8-17), the medbay with its ward and surgery (cols
// 19-28), the greenhouse (cols 30-41), and the power plant with its reactor and battery bay
// (cols 43-56), each with a door from the concourse.
//
// An air lock below the workshop, the surgery, the greenhouse, and the battery bay is a chamber
// of three tiles with a door at each end (rows 36-38), and leads onto the surface (rows 39-47,
// cols 6-57): the garage of four bays with a rover on each and the apron in front of their
// rover doors, which is open to the regolith on its south. Each is a room that holds no air
// ([rooms.md](../../../../docs/explanation/rooms.md)).
func NewDefaultTileMap() *maps.TileMap {
	m := maps.NewTileMap(62, 56)
	b := builder{m}

	b.operations()
	b.habitat()
	b.concourse()
	b.south()
	b.surface()

	b.furnishOperations()
	b.furnishHabitat()
	b.furnishConcourse()
	b.furnishSouth()

	return m
}

// operations draws the old core of the base.
func (b builder) operations() {
	m := b.m

	b.floor(4, 10, 9, 17)   // hub
	b.floor(4, 21, 9, 28)   // lab
	b.floor(6, 18, 7, 20)   // two-tile passage from the hub to the lab
	b.floor(1, 12, 3, 24)   // gallery
	b.floor(14, 8, 20, 15)  // store
	b.floor(10, 11, 13, 11) // one-tile corridor from the hub to the store
	b.floor(14, 21, 20, 30) // hangar
	b.floor(10, 24, 13, 26) // three-tile passage from the lab to the hangar
	b.floor(16, 16, 16, 20) // upper one-tile corridor from the store to the hangar
	b.floor(19, 16, 19, 20) // lower one-tile corridor from the store to the hangar

	// Split the gallery from the hub and the lab, with a door into each
	for col := 12; col <= 17; col++ {
		m.SetEdge(3, col, maps.SouthEdge, maps.EdgeWall)
	}
	for col := 21; col <= 24; col++ {
		m.SetEdge(3, col, maps.SouthEdge, maps.EdgeWall)
	}
	b.horizontalDoor(3, 14)
	b.horizontalDoor(3, 23)

	// Doors at each end of the corridor from the hub to the store
	b.horizontalDoor(9, 11)
	b.horizontalDoor(13, 11)

	// One door on each of the corridors from the store to the hangar, both at the store end
	b.verticalDoor(16, 15)
	b.verticalDoor(19, 15)

	// Wall stubs to walk around
	for row := 7; row <= 9; row++ {
		m.SetEdge(row, 14, maps.EastEdge, maps.EdgeWall)
	}
	for row := 14; row <= 17; row++ {
		m.SetEdge(row, 28, maps.EastEdge, maps.EdgeWall)
	}
}

// habitat draws the mess hall, the wardroom, the crew corridor, the cabins, and the corridors
// that join them to the rest.
func (b builder) habitat() {
	b.floor(1, 34, 9, 43)   // mess hall
	b.floor(1, 44, 9, 54)   // wardroom
	b.floor(10, 34, 10, 56) // crew corridor
	b.floor(11, 34, 16, 53) // the five cabins, 34-37, 38-41, 42-45, 46-49, 50-53
	b.floor(11, 56, 23, 56) // east corridor, from the crew corridor to the concourse
	b.floor(6, 29, 6, 33)   // corridor from the lab to the mess hall
	b.floor(2, 25, 2, 33)   // corridor from the gallery to the mess hall

	// The mess hall and the wardroom, and both from the crew corridor, with a door each
	b.wallRightOf(43, 1, 9)
	b.verticalDoor(5, 43)
	b.wallBelow(9, 34, 54)
	b.horizontalDoor(9, 38)
	b.horizontalDoor(9, 49)

	// Each cabin has a door from the crew corridor, and a wall between it and the next
	b.wallBelow(10, 34, 53)
	for _, col := range []int{35, 39, 43, 47, 51} {
		b.horizontalDoor(10, col)
	}
	for _, col := range []int{37, 41, 45, 49} {
		b.wallRightOf(col, 11, 16)
	}

	// Doors at both ends of the corridors in and out of the habitat
	b.verticalDoor(6, 28)
	b.verticalDoor(6, 33)
	b.verticalDoor(2, 24)
	b.verticalDoor(2, 33)
	b.horizontalDoor(11, 56)
	b.horizontalDoor(23, 56)
}

// concourse draws the hall along the south of the base, and the ways into it from the store and
// the hangar.
func (b builder) concourse() {
	b.floor(24, 8, 27, 56)  // concourse
	b.floor(21, 10, 23, 10) // one-tile corridor from the store
	b.floor(21, 24, 23, 26) // three-tile passage from the hangar

	b.horizontalDoor(20, 10)
	b.horizontalDoor(23, 10)
	for col := 24; col <= 26; col++ {
		b.horizontalDoor(20, col)
	}
}

// south draws the rooms along the south of the concourse, and the chambers of the air locks.
func (b builder) south() {
	b.floor(28, 8, 35, 17)  // workshop
	b.floor(28, 19, 35, 28) // medbay: the ward, 19-23, and the surgery, 24-28
	b.floor(28, 30, 35, 41) // greenhouse
	b.floor(28, 43, 35, 56) // power plant: the reactor, 43-49, and the battery bay, 50-56

	b.wallBelow(27, 8, 56)
	for _, col := range []int{12, 23, 35, 49} {
		b.horizontalDoor(27, col)
	}

	b.wallRightOf(23, 28, 35)
	b.verticalDoor(31, 23)
	b.wallRightOf(49, 28, 35)
	b.verticalDoor(31, 49)

	// A chamber of three tiles under each of four rooms, with a door at each end
	for _, col := range []int{13, 26, 36, 53} {
		b.floor(36, col, 38, col)
		b.horizontalDoor(35, col)
		b.horizontalDoor(38, col)
	}
}

// surface draws the garage and the ground in front of it: floor with a wall between each pair
// of bays and along the south of them, a rover door of five doors in the middle of each bay's
// part of that wall, a hole in the hull at the west end of the garage, and the south edge of
// the apron open, so that a rover drives off the floor onto the regolith.
func (b builder) surface() {
	b.floor(39, 6, 47, 57)
	b.m.SetEdge(43, 5, maps.EastEdge, maps.EdgeOpen)

	for col := 6; col <= 57; col++ {
		b.m.SetEdge(47, col, maps.SouthEdge, maps.EdgeOpen)
	}

	// Four bays of 13 tiles, in cols 6-18, 19-31, 32-44, and 45-57
	for _, col := range []int{18, 31, 44} {
		b.wallRightOf(col, 40, defaultBayDoorRow)
	}
	b.wallBelow(defaultBayDoorRow, 6, 57)
	for _, middle := range defaultBayCols {
		for col := middle - 2; col <= middle+2; col++ {
			b.horizontalDoor(defaultBayDoorRow, col)
		}
	}
}

// furnishOperations puts the fixtures in the rooms of the old core. Each has some, against its
// walls and clear of what has to be reached: the doors and the openings into the passages, the
// places where the npcs, the charges, and the beacon start, and where the player starts, so that
// no one is born inside one and every room can still be crossed.
func (b builder) furnishOperations() {
	// The hub: a table with a chair at it, and a bench by the passage to the lab
	b.place(maps.FixtureTable, 6, 11)
	b.place(maps.FixtureChair, 6, 10)
	b.place(maps.FixtureBench, 8, 17)

	// The lab: consoles along its north wall, on either side of the door from the gallery,
	// and lockers along the west wall below the passage from the hub
	b.place(maps.FixtureConsole, 4, 21)
	b.place(maps.FixtureConsole, 4, 22)
	b.place(maps.FixtureConsole, 4, 26)
	b.place(maps.FixtureConsole, 4, 27)
	b.place(maps.FixtureLocker, 8, 21)
	b.place(maps.FixtureLocker, 9, 21)

	// The gallery: a console at each end of its north wall
	b.place(maps.FixtureConsole, 1, 15)
	b.place(maps.FixtureConsole, 1, 21)

	// The store: crates in the north west corner and along the south wall, and lockers down
	// the west wall
	b.place(maps.FixtureCrate, 14, 8)
	b.place(maps.FixtureCrate, 14, 9)
	b.place(maps.FixtureCrate, 15, 8)
	b.place(maps.FixtureCrate, 20, 13)
	b.place(maps.FixtureCrate, 20, 14)
	b.place(maps.FixtureLocker, 17, 8)
	b.place(maps.FixtureLocker, 18, 8)
	b.place(maps.FixtureLocker, 19, 8)

	// The hangar: crates along its south wall, clear of the passage to the concourse, and
	// lockers beside the corridors from the store
	b.place(maps.FixtureCrate, 20, 22)
	b.place(maps.FixtureCrate, 20, 23)
	b.place(maps.FixtureCrate, 20, 28)
	b.place(maps.FixtureCrate, 14, 30)
	b.place(maps.FixtureCrate, 15, 30)
	b.place(maps.FixtureLocker, 17, 21)
	b.place(maps.FixtureLocker, 18, 21)
}

// furnishHabitat puts the fixtures in the mess hall, the wardroom, and the cabins.
func (b builder) furnishHabitat() {
	// The mess hall: two tables with chairs and benches, consoles and lockers on the north
	// wall, and crates in the south east corner. The doors are on the west, in rows 2 and 6, on
	// the east, in row 5, and on the south, in column 38, and are left clear.
	b.place(maps.FixtureTable, 3, 37)
	b.place(maps.FixtureChair, 3, 36)
	b.place(maps.FixtureChair, 4, 36)
	b.place(maps.FixtureTable, 3, 40)
	b.place(maps.FixtureChair, 3, 39)
	b.place(maps.FixtureChair, 4, 39)
	b.place(maps.FixtureBench, 7, 36)
	b.place(maps.FixtureBench, 7, 40)
	b.place(maps.FixtureConsole, 1, 36)
	b.place(maps.FixtureConsole, 1, 37)
	b.place(maps.FixtureLocker, 1, 42)
	b.place(maps.FixtureLocker, 1, 43)
	b.place(maps.FixtureCrate, 8, 42)
	b.place(maps.FixtureCrate, 8, 43)
	b.place(maps.FixtureCrate, 9, 43)

	// The wardroom: a table with chairs, benches along the sides, consoles on the north wall,
	// crates in the north east corner, and a second table in the south east
	b.place(maps.FixtureTable, 4, 49)
	b.place(maps.FixtureChair, 4, 48)
	b.place(maps.FixtureChair, 5, 48)
	b.place(maps.FixtureChair, 4, 50)
	b.place(maps.FixtureBench, 6, 45)
	b.place(maps.FixtureBench, 5, 54)
	b.place(maps.FixtureConsole, 1, 46)
	b.place(maps.FixtureConsole, 1, 47)
	b.place(maps.FixtureConsole, 1, 48)
	b.place(maps.FixtureCrate, 1, 53)
	b.place(maps.FixtureCrate, 1, 54)
	b.place(maps.FixtureTable, 7, 52)
	b.place(maps.FixtureChair, 7, 51)

	// The cabins: each has the same, with the door above its second column: a bench against
	// the west wall for a bunk, lockers by the door, and a table and a chair at the east wall
	for _, west := range []int{34, 38, 42, 46, 50} {
		b.place(maps.FixtureBench, 15, west)
		b.place(maps.FixtureLocker, 11, west+3)
		b.place(maps.FixtureLocker, 12, west+3)
		b.place(maps.FixtureTable, 13, west+3)
		b.place(maps.FixtureChair, 13, west+2)
	}
}

// furnishConcourse puts the fixtures in the hall: lockers and consoles against its north wall,
// benches along its south, and crates at the ends. The doors of the rooms below are in columns
// 12, 23, 35, and 49, the corridor from the store is at column 10, and the passage from the
// hangar at columns 24 to 26, and those are left clear.
func (b builder) furnishConcourse() {
	b.place(maps.FixtureLocker, 24, 15)
	b.place(maps.FixtureLocker, 24, 16)
	b.place(maps.FixtureLocker, 24, 40)
	b.place(maps.FixtureLocker, 24, 41)
	b.place(maps.FixtureConsole, 24, 44)
	b.place(maps.FixtureConsole, 24, 45)
	b.place(maps.FixtureConsole, 24, 30)
	b.place(maps.FixtureBench, 26, 19)
	b.place(maps.FixtureBench, 26, 30)
	b.place(maps.FixtureBench, 26, 42)
	b.place(maps.FixtureCrate, 27, 9)
	b.place(maps.FixtureCrate, 27, 52)
	b.place(maps.FixtureCrate, 27, 53)
	b.place(maps.FixtureCrate, 26, 53)
	b.place(maps.FixtureTable, 25, 54)
	b.place(maps.FixtureChair, 25, 53)
}

// furnishSouth puts the fixtures in the workshop, the medbay, the greenhouse, the power plant,
// and the surface. Each keeps clear the doors from the concourse, between the halves of a room,
// and of the air locks, and a lane to each.
func (b builder) furnishSouth() {
	// The workshop: lockers along the north wall, tables to work at, a giant thing for a
	// lathe, and crates in the south east corner. The door from the concourse is in column 12
	// and the air lock in column 13.
	b.place(maps.FixtureLocker, 28, 8)
	b.place(maps.FixtureLocker, 28, 9)
	b.place(maps.FixtureLocker, 28, 16)
	b.place(maps.FixtureLocker, 28, 17)
	b.place(maps.FixtureTable, 30, 9)
	b.place(maps.FixtureChair, 30, 10)
	b.place(maps.FixtureTable, 30, 15)
	b.place(maps.FixtureChair, 30, 16)
	b.place(maps.FixtureConsole, 33, 8)
	b.place(maps.FixtureConsole, 33, 9)
	b.place(maps.FixtureGiantThing, 32, 16)
	b.place(maps.FixtureCrate, 34, 16)
	b.place(maps.FixtureCrate, 34, 17)
	b.place(maps.FixtureCrate, 35, 17)

	// The ward, cols 19-23: beds along the walls with lockers at the head of them. The door from
	// the concourse is in column 23, and the door to the surgery in row 31.
	b.place(maps.FixtureLocker, 28, 19)
	b.place(maps.FixtureLocker, 28, 20)
	b.place(maps.FixtureBench, 29, 19)
	b.place(maps.FixtureBench, 29, 21)
	b.place(maps.FixtureBench, 33, 19)
	b.place(maps.FixtureBench, 33, 21)
	b.place(maps.FixtureChair, 32, 22)

	// The surgery, cols 24-28: an operating table, consoles, and lockers. The air lock is in
	// column 26.
	b.place(maps.FixtureTable, 30, 27)
	b.place(maps.FixtureChair, 30, 26)
	b.place(maps.FixtureConsole, 28, 25)
	b.place(maps.FixtureConsole, 28, 26)
	b.place(maps.FixtureConsole, 28, 27)
	b.place(maps.FixtureConsole, 28, 28)
	b.place(maps.FixtureLocker, 33, 28)
	b.place(maps.FixtureLocker, 34, 28)
	b.place(maps.FixtureLocker, 35, 28)

	// The greenhouse: beds of tables on both sides of an aisle that runs from the door in
	// column 35 to the air lock in column 36, seed crates in the north corners, and consoles
	for _, col := range []int{31, 33, 38, 40} {
		b.place(maps.FixtureTable, 30, col)
		b.place(maps.FixtureTable, 33, col)
	}
	b.place(maps.FixtureCrate, 28, 32)
	b.place(maps.FixtureCrate, 28, 33)
	b.place(maps.FixtureCrate, 28, 38)
	b.place(maps.FixtureCrate, 28, 39)
	b.place(maps.FixtureConsole, 28, 30)
	b.place(maps.FixtureConsole, 28, 31)
	b.place(maps.FixtureConsole, 28, 41)

	// The reactor, cols 43-49: giant things for the generators, consoles, and lockers. The door
	// from the concourse is in column 49, and the door to the battery bay in row 31.
	b.place(maps.FixtureGiantThing, 29, 44)
	b.place(maps.FixtureGiantThing, 29, 47)
	b.place(maps.FixtureGiantThing, 33, 45)
	b.place(maps.FixtureConsole, 28, 43)
	b.place(maps.FixtureConsole, 28, 44)
	b.place(maps.FixtureConsole, 28, 45)
	b.place(maps.FixtureLocker, 33, 43)
	b.place(maps.FixtureLocker, 34, 43)
	b.place(maps.FixtureLocker, 35, 43)

	// The battery bay, cols 50-56: crates stacked in the north east, lockers on the west wall,
	// and a giant thing. The air lock is in column 53.
	b.place(maps.FixtureCrate, 29, 55)
	b.place(maps.FixtureCrate, 29, 56)
	b.place(maps.FixtureCrate, 30, 56)
	b.place(maps.FixtureLocker, 33, 50)
	b.place(maps.FixtureLocker, 34, 50)
	b.place(maps.FixtureLocker, 35, 50)
	b.place(maps.FixtureConsole, 28, 51)
	b.place(maps.FixtureConsole, 28, 52)
	b.place(maps.FixtureGiantThing, 32, 55)

	// The garage: cargo crates in the north west corner of the first bay and the north east of
	// the last, clear of the nearest rover and of the air locks along the walk
	b.place(maps.FixtureCrate, 40, 6)
	b.place(maps.FixtureCrate, 40, 7)
	b.place(maps.FixtureCrate, 40, 56)
	b.place(maps.FixtureCrate, 40, 57)
}

// DefaultNpcSpawns returns the npcs that populate the default map. Most of them step around
// other bodies, and of those most find another way when one blocks them. The operations sector,
// the habitat, and the concourse with the rooms south of it each have npcs of all four
// behaviors. Some of them have a charge on them, which is had by looting them once they are dead.
func DefaultNpcSpawns() []npc.Spawn {
	charge := []world.ObjectKind{world.ObjectCharge}

	return []npc.Spawn{
		{Position: maps.TileCenter(5, 16), Behavior: npc.BehaviorReroute},                                                // hub
		{Position: maps.TileCenter(8, 16), Behavior: npc.BehaviorHold, Carries: charge},                                  // hub
		{Position: maps.TileCenter(5, 23), Behavior: npc.BehaviorReroute},                                                // lab
		{Position: maps.TileCenter(6, 27), Behavior: npc.BehaviorWait, Carries: charge},                                  // lab
		{Position: maps.TileCenter(8, 26), Behavior: npc.BehaviorShove},                                                  // lab
		{Position: maps.TileCenter(2, 18), Behavior: npc.BehaviorWait},                                                   // gallery
		{Position: maps.TileCenter(16, 10), Behavior: npc.BehaviorReroute},                                               // store
		{Position: maps.TileCenter(19, 13), Behavior: npc.BehaviorHold},                                                  // store
		{Position: maps.TileCenter(16, 23), Behavior: npc.BehaviorReroute},                                               // hangar
		{Position: maps.TileCenter(19, 27), Behavior: npc.BehaviorShove, Carries: charge},                                // hangar
		{Position: maps.TileCenter(5, 38), Behavior: npc.BehaviorReroute},                                                // mess hall
		{Position: maps.TileCenter(8, 38), Behavior: npc.BehaviorHold},                                                   // mess hall
		{Position: maps.TileCenter(2, 40), Behavior: npc.BehaviorWait, Carries: charge},                                  // mess hall
		{Position: maps.TileCenter(6, 42), Behavior: npc.BehaviorShove},                                                  // mess hall
		{Position: maps.TileCenter(6, 47), Behavior: npc.BehaviorReroute},                                                // wardroom
		{Position: maps.TileCenter(8, 46), Behavior: npc.BehaviorWait},                                                   // wardroom
		{Position: maps.TileCenter(3, 52), Behavior: npc.BehaviorHold},                                                   // wardroom
		{Position: maps.TileCenter(14, 35), Behavior: npc.BehaviorReroute},                                               // cabin
		{Position: maps.TileCenter(14, 43), Behavior: npc.BehaviorWait},                                                  // cabin
		{Position: maps.TileCenter(14, 51), Behavior: npc.BehaviorShove},                                                 // cabin
		{Position: maps.TileCenter(25, 15), Behavior: npc.BehaviorReroute, Role: world.RoleFreightHandler},               // concourse
		{Position: maps.TileCenter(25, 33), Behavior: npc.BehaviorReroute, Role: world.RoleFreightHandler, StartStep: 1}, // concourse
		{Position: maps.TileCenter(26, 46), Behavior: npc.BehaviorShove, Carries: charge},                                // concourse
		{Position: maps.TileCenter(31, 11), Behavior: npc.BehaviorReroute},                                               // workshop
		{Position: maps.TileCenter(33, 14), Behavior: npc.BehaviorWait},                                                  // workshop
		{Position: maps.TileCenter(31, 21), Behavior: npc.BehaviorReroute},                                               // ward
		{Position: maps.TileCenter(34, 23), Behavior: npc.BehaviorHold},                                                  // ward
		{Position: maps.TileCenter(32, 25), Behavior: npc.BehaviorShove},                                                 // surgery
		{Position: maps.TileCenter(32, 34), Behavior: npc.BehaviorReroute},                                               // greenhouse
		{Position: maps.TileCenter(31, 37), Behavior: npc.BehaviorWait},                                                  // greenhouse
		{Position: maps.TileCenter(31, 46), Behavior: npc.BehaviorReroute},                                               // reactor
		{Position: maps.TileCenter(34, 48), Behavior: npc.BehaviorHold, Carries: charge},                                 // reactor
		{Position: maps.TileCenter(31, 52), Behavior: npc.BehaviorShove},                                                 // battery bay
	}
}

// defaultObjectSpawns returns the objects that the default level starts with: a charge
// across the room from the player, and one in a corner of the room above, of the room
// below, and of the hangar, one in the mess hall, the workshop, the greenhouse, the reactor, and the
// concourse, and a beacon in the west end of the gallery, which hums where the player can
// hear it from the hub, two crates on the walk of the garage, and a canister of air by each air lock. Each lies clear of the doors and of where the npcs start.
func defaultObjectSpawns() []ObjectSpawn {
	spawns := []ObjectSpawn{
		{Kind: world.ObjectCharge, Position: math.Vector{X: 672, Y: 288}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 1568, Y: 96}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 544, Y: 1312}},
		{Kind: world.ObjectCharge, Position: math.Vector{X: 1952, Y: 1312}},
		{Kind: world.ObjectCharge, Position: maps.TileCenter(8, 35)},
		{Kind: world.ObjectCharge, Position: maps.TileCenter(25, 22)},
		{Kind: world.ObjectCharge, Position: maps.TileCenter(35, 11)},
		{Kind: world.ObjectCharge, Position: maps.TileCenter(35, 40)},
		{Kind: world.ObjectCharge, Position: maps.TileCenter(35, 47)},
		{Kind: world.ObjectBeacon, Position: maps.TileCenter(2, 12)},

		// Two crates on the walk of the garage, by the first two bays, which a body pushes to a
		// rover and the rover loads
		{Kind: world.ObjectCrate, Position: maps.TileCenter(defaultBayRow-3, defaultBayCols[0]-3)},
		{Kind: world.ObjectCrate, Position: maps.TileCenter(defaultBayRow-3, defaultBayCols[1]-2)},
	}

	// A spare canister of air lies on the side of the base of each air lock, beside its rack
	for _, lock := range defaultAirLocks {
		spawns = append(spawns, ObjectSpawn{Kind: world.ObjectCanister, Position: maps.TileCenter(lock.Row-3, lock.Col-1)})
	}

	return spawns
}

// defaultRobotSpawns returns where the robots of the default level start, the middles of
// defaultRobots.
func defaultRobotSpawns() []math.Vector {
	spawns := make([]math.Vector, 0, len(defaultRobots))
	for _, tile := range defaultRobots {
		spawns = append(spawns, maps.TileCenter(tile.Row, tile.Col))
	}

	return spawns
}
